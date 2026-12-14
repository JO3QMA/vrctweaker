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

function collectEntrypointTexts() {
  const texts = [];

  const pkg = JSON.parse(
    readFileSync(join(frontendRoot, "package.json"), "utf8"),
  );
  texts.push(Object.values(pkg.scripts ?? {}).join("\n"));

  const makefilePath = join(repoRoot, "Makefile");
  if (existsSync(makefilePath)) {
    texts.push(readFileSync(makefilePath, "utf8"));
  }

  const workflowsDir = join(repoRoot, ".github", "workflows");
  if (existsSync(workflowsDir)) {
    for (const name of readdirSync(workflowsDir)) {
      if (name.endsWith(".yml") || name.endsWith(".yaml")) {
        texts.push(readFileSync(join(workflowsDir, name), "utf8"));
      }
    }
  }

  return texts.join("\n");
}

test("every non-test file in frontend/scripts/ is wired into package.json, Makefile, or CI workflows", () => {
  const entrypoints = collectEntrypointTexts();
  const scriptFiles = readdirSync(scriptsDir)
    .filter(
      (name) => SCRIPT_FILE_PATTERN.test(name) && !TEST_FILE_PATTERN.test(name),
    )
    .sort();

  const unreferenced = scriptFiles.filter(
    (name) => !entrypoints.includes(`scripts/${name}`),
  );

  assert.deepEqual(
    unreferenced,
    [],
    `Unreferenced script(s) in frontend/scripts/: ${unreferenced.join(", ")}. Wire them into frontend/package.json scripts (or Makefile / CI) or delete dead one-shot generators.`,
  );
});
