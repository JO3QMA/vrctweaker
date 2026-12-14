import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const scriptsDir = dirname(fileURLToPath(import.meta.url));
const frontendRoot = resolve(scriptsDir, "..");
const repoRoot = resolve(frontendRoot, "..");

const TEST_FILE_PATTERN = /\.(test|spec)\.[cm]?[jt]s$/;
const SCRIPT_FILE_PATTERN = /\.[cm]?[jt]s$/;

function escapeRegExp(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function listScriptFilesRecursive(dir, prefix = "") {
  const out = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const rel = prefix ? `${prefix}/${entry.name}` : entry.name;
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      out.push(...listScriptFilesRecursive(full, rel));
    } else if (
      entry.isFile() &&
      SCRIPT_FILE_PATTERN.test(entry.name) &&
      !TEST_FILE_PATTERN.test(entry.name)
    ) {
      out.push(rel);
    }
  }
  return out.sort();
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

function extractWorkflowRunCommands(yamlText) {
  const commands = [];
  const lines = yamlText.split(/\r?\n/);
  for (let i = 0; i < lines.length; i += 1) {
    const line = lines[i];
    const match = /^(\s*)(?:-\s+)?run:\s*(.*)$/.exec(line);
    if (!match) continue;

    const baseIndent = match[1].length;
    const rest = match[2].trim();
    if (/^[|>][+-]?$/.test(rest)) {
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
    } else {
      const cmd = stripShellComment(rest);
      if (cmd) commands.push(cmd);
    }
  }
  return commands;
}

function isScriptInvokedInCommands(commands, relPath) {
  const refPattern = new RegExp(
    `(?:^|[\\s"'=])(?:\\./|frontend/)?scripts/${escapeRegExp(relPath)}(?:$|[\\s"'&|;)])`,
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

  const workflowsDir = join(repoRoot, ".github", "workflows");
  if (existsSync(workflowsDir)) {
    for (const name of readdirSync(workflowsDir)) {
      if (name.endsWith(".yml") || name.endsWith(".yaml")) {
        commands.push(
          ...extractWorkflowRunCommands(
            readFileSync(join(workflowsDir, name), "utf8"),
          ),
        );
      }
    }
  }

  return commands;
}

test("every non-test file in frontend/scripts/ (recursively) is invoked by package.json, Makefile, or CI workflows", () => {
  const commands = collectEntrypointCommands();
  const scriptFiles = listScriptFilesRecursive(scriptsDir);

  const unreferenced = scriptFiles.filter(
    (relPath) => !isScriptInvokedInCommands(commands, relPath),
  );

  assert.deepEqual(
    unreferenced,
    [],
    `Unreferenced script(s) in frontend/scripts/: ${unreferenced.join(", ")}. Wire them into frontend/package.json scripts (or Makefile / CI) or delete dead one-shot generators.`,
  );
});

test("ignores comments and echo lines when checking script references", () => {
  const makefileCmds = extractMakefileCommands(
    [
      "# node scripts/orphan.mjs",
      "help:",
      "\t@echo 'run node scripts/orphan.mjs'",
      "\t# node scripts/orphan.mjs",
      "\tnode scripts/nested/real.mjs # comment scripts/orphan.mjs",
    ].join("\n"),
  );
  const workflowCmds = extractWorkflowRunCommands(
    [
      "jobs:",
      "  test:",
      "    steps:",
      "      - name: Mention scripts/orphan.mjs",
      "        run: |",
      "          # node scripts/orphan.mjs",
      "          echo scripts/orphan.mjs",
      "          node frontend/scripts/nested/ci-tool.mjs",
    ].join("\n"),
  );
  const all = [...makefileCmds, ...workflowCmds];

  assert.equal(isScriptInvokedInCommands(all, "orphan.mjs"), false);
  assert.equal(isScriptInvokedInCommands(all, "nested/real.mjs"), true);
  assert.equal(isScriptInvokedInCommands(all, "nested/ci-tool.mjs"), true);
});
