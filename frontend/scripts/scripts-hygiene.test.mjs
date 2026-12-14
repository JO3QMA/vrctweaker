import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join, posix, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const scriptsDir = dirname(fileURLToPath(import.meta.url));
const frontendRoot = resolve(scriptsDir, "..");
const repoRoot = resolve(frontendRoot, "..");

const TEST_FILE_PATTERN = /\.(test|spec)\.[cm]?[jt]s$/;
const SCRIPT_FILE_PATTERN = /\.[cm]?[jt]s$/;
const YAML_FILE_PATTERN = /\.ya?ml$/;
const RELATIVE_IMPORT_PATTERN =
  /(?:(?:import|export)\s+(?:[^"'`]*?\s+from\s+)?|import\s*\(\s*|require\s*\(\s*)["'](\.\.?\/[^"']+)["']/g;

function escapeRegExp(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function listFilesRecursive(dir, predicate, prefix = "") {
  const out = [];
  if (!existsSync(dir)) return out;
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const rel = prefix ? `${prefix}/${entry.name}` : entry.name;
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      out.push(...listFilesRecursive(full, predicate, rel));
    } else if (entry.isFile() && predicate(entry.name, rel)) {
      out.push(rel);
    }
  }
  return out.sort();
}

function listScriptFilesRecursive(dir) {
  return listFilesRecursive(
    dir,
    (name) => SCRIPT_FILE_PATTERN.test(name) && !TEST_FILE_PATTERN.test(name),
  );
}

function stripShellComment(line) {
  return line.replace(/(^|\s)#.*$/, "").trim();
}

function extractMakefileCommands(text) {
  return text
    .split(/\r?\n/)
    .filter((line) => line.startsWith("\t"))
    .map((line) => stripShellComment(line.replace(/^\t+/, "")))
    .filter(Boolean);
}

function extractYamlRunCommands(yamlText) {
  const commands = [];
  const lines = yamlText.split(/\r?\n/);
  for (let i = 0; i < lines.length; i += 1) {
    const line = lines[i];
    const match = /^(\s*)(?:-\s+)?run:\s*(.*)$/.exec(line);
    if (!match) continue;

    const baseIndent = match[1].length;
    const rest = stripShellComment(match[2]);
    if (/^[|>](?:[+-]?\d+|\d+[+-]?|[+-])?$/.test(rest)) {
      let blockIndent = null;
      for (i += 1; i < lines.length; i += 1) {
        const blockLine = lines[i];
        if (!blockLine.trim()) continue;
        const indent = blockLine.length - blockLine.trimStart().length;
        if (blockIndent === null) {
          if (indent <= baseIndent) {
            i -= 1;
            break;
          }
          blockIndent = indent;
        } else if (indent < blockIndent) {
          i -= 1;
          break;
        }
        const cmd = stripShellComment(blockLine.trim());
        if (cmd) commands.push(cmd);
      }
    } else if (rest) {
      commands.push(rest);
    }
  }
  return commands;
}

function isScriptInvokedInCommands(commands, relPath) {
  const refPattern = new RegExp(
    `(?:^|[\\s"'=])(?:\\./)?(?:frontend/)?scripts/${escapeRegExp(relPath)}(?:$|[\\s"'&|;)])`,
  );

  for (const command of commands) {
    const subcommands = command.split(/\s*(?:&&|\|\||;|\|)\s*/);
    for (const rawSub of subcommands) {
      const sub = rawSub.replace(/^[@+-]+/, "").trim();
      if (!sub || /^(?:echo|printf)\b/.test(sub)) {
        continue;
      }
      if (refPattern.test(sub)) {
        return true;
      }
    }
  }
  return false;
}

function extractRelativeScriptImports(source, fromRelPath) {
  const fromDir = posix.dirname(fromRelPath);
  const targets = [];
  for (const match of source.matchAll(RELATIVE_IMPORT_PATTERN)) {
    const normalized = posix.normalize(posix.join(fromDir, match[1]));
    if (!normalized.startsWith("..")) {
      targets.push(normalized);
    }
  }
  return targets;
}

function collectReachableScripts(scriptFiles, directRefs, readSource) {
  const known = new Set(scriptFiles);
  const reachable = new Set();
  const queue = [];

  for (const relPath of directRefs) {
    if (known.has(relPath) && !reachable.has(relPath)) {
      reachable.add(relPath);
      queue.push(relPath);
    }
  }

  while (queue.length > 0) {
    const current = queue.shift();
    const source = readSource(current);
    for (const target of extractRelativeScriptImports(source, current)) {
      const candidates = [
        target,
        `${target}.mjs`,
        `${target}.js`,
        `${target}.cjs`,
        `${target}.ts`,
      ];
      for (const candidate of candidates) {
        if (known.has(candidate) && !reachable.has(candidate)) {
          reachable.add(candidate);
          queue.push(candidate);
        }
      }
    }
  }

  return reachable;
}

function collectEntrypointCommands() {
  const commands = [];

  const pkg = JSON.parse(
    readFileSync(join(frontendRoot, "package.json"), "utf8"),
  );
  for (const value of Object.values(pkg.scripts ?? {})) {
    if (typeof value === "string") {
      const cmd = stripShellComment(value);
      if (cmd) commands.push(cmd);
    }
  }

  const makefilePath = join(repoRoot, "Makefile");
  if (existsSync(makefilePath)) {
    commands.push(
      ...extractMakefileCommands(readFileSync(makefilePath, "utf8")),
    );
  }

  const lefthookPath = join(repoRoot, "lefthook.yml");
  if (existsSync(lefthookPath)) {
    commands.push(
      ...extractYamlRunCommands(readFileSync(lefthookPath, "utf8")),
    );
  }

  for (const relDir of [
    join(".github", "workflows"),
    join(".github", "actions"),
  ]) {
    const absDir = join(repoRoot, relDir);
    for (const relYaml of listFilesRecursive(absDir, (name) =>
      YAML_FILE_PATTERN.test(name),
    )) {
      commands.push(
        ...extractYamlRunCommands(readFileSync(join(absDir, relYaml), "utf8")),
      );
    }
  }

  return commands;
}

test("every non-test file in frontend/scripts/ (recursively) is reachable from package.json, Makefile, lefthook.yml, or GitHub workflows/actions", () => {
  const commands = collectEntrypointCommands();
  const scriptFiles = listScriptFilesRecursive(scriptsDir);

  const directRefs = scriptFiles.filter((relPath) =>
    isScriptInvokedInCommands(commands, relPath),
  );
  const reachable = collectReachableScripts(
    scriptFiles,
    directRefs,
    (relPath) => readFileSync(join(scriptsDir, relPath), "utf8"),
  );
  const unreferenced = scriptFiles.filter((relPath) => !reachable.has(relPath));

  assert.deepEqual(
    unreferenced,
    [],
    `Unreferenced script(s) in frontend/scripts/: ${unreferenced.join(", ")}. Wire them into frontend/package.json scripts (or Makefile / lefthook.yml / GitHub workflows/actions), import them from a wired script, or delete dead one-shot generators.`,
  );
});

test("handles comments, echo lines, ./frontend/scripts prefix, and YAML indented block scalars", () => {
  const makefileCmds = extractMakefileCommands(
    [
      "# node scripts/orphan.mjs",
      "help:",
      "\t@echo 'run node scripts/orphan.mjs'",
      "\t# node scripts/orphan.mjs",
      "\tnode scripts/nested/real.mjs # comment scripts/orphan.mjs",
      "\tnode ./frontend/scripts/dot-prefix.mjs",
    ].join("\n"),
  );
  const yamlCmds = extractYamlRunCommands(
    [
      "jobs:",
      "  test:",
      "    steps:",
      "      - name: Mention scripts/orphan.mjs",
      "        run: |2",
      "          # node scripts/orphan.mjs",
      "          echo scripts/orphan.mjs",
      "          node frontend/scripts/nested/ci-tool.mjs",
      "      - name: Explicit strip + indent",
      "        run: |-2 # trailing header comment",
      "          node ./frontend/scripts/action-tool.mjs",
    ].join("\n"),
  );
  const all = [...makefileCmds, ...yamlCmds];

  assert.equal(isScriptInvokedInCommands(all, "orphan.mjs"), false);
  assert.equal(isScriptInvokedInCommands(all, "nested/real.mjs"), true);
  assert.equal(isScriptInvokedInCommands(all, "dot-prefix.mjs"), true);
  assert.equal(isScriptInvokedInCommands(all, "nested/ci-tool.mjs"), true);
  assert.equal(isScriptInvokedInCommands(all, "action-tool.mjs"), true);
});

test("treats shared helpers imported by wired scripts as reachable while rejecting dead islands", () => {
  const files = {
    "entry.mjs": 'import { helper } from "./lib/util.mjs"; void helper;',
    "lib/util.mjs": "export const helper = 1;",
    "dead-a.mjs": 'import { x } from "./dead-b.mjs"; void x;',
    "dead-b.mjs": "export const x = 2;",
  };
  const reachable = collectReachableScripts(
    Object.keys(files),
    ["entry.mjs"],
    (relPath) => files[relPath],
  );

  assert.deepEqual([...reachable].sort(), ["entry.mjs", "lib/util.mjs"]);
});
