import assert from "node:assert/strict";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { ESLint } from "eslint";

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const eslint = new ESLint({ cwd: frontendRoot });

async function lintSnippet(code, filePath = "src/wails/sample.ts") {
  const [result] = await eslint.lintText(code, {
    filePath: resolve(frontendRoot, filePath),
  });
  return result.messages;
}

function assertOnlyRestrictedRule(messages) {
  const restricted = messages.filter(
    (m) => m.ruleId === "@typescript-eslint/no-restricted-imports",
  );
  const otherErrors = messages.filter(
    (m) =>
      m.ruleId !== "@typescript-eslint/no-restricted-imports" &&
      m.severity === 2,
  );
  assert.equal(
    restricted.length,
    1,
    `unexpected messages: ${JSON.stringify(messages)}`,
  );
  assert.equal(restricted[0].severity, 2);
  assert.equal(
    otherErrors.length,
    0,
    `unexpected other errors: ${JSON.stringify(otherErrors)}`,
  );
  assert.match(restricted[0].message, /import type/);
}

test("rejects runtime value import from generated wailsjs models", async () => {
  const messages = await lintSnippet(
    [
      'import { wailsapp } from "../../wailsjs/go/models";',
      "export const dto = new wailsapp.ScreenshotExportOptionsDTO();",
    ].join("\n"),
  );
  assertOnlyRestrictedRule(messages);
});

test("rejects bare wailsjs runtime import without leading relative prefix", async () => {
  const messages = await lintSnippet(
    [
      'import { wailsapp } from "wailsjs/go/models";',
      "export const dto = wailsapp;",
    ].join("\n"),
  );
  assertOnlyRestrictedRule(messages);
});

test("rejects runtime namespace import from generated wailsjs bindings", async () => {
  const messages = await lintSnippet(
    [
      'import * as WailsApp from "../../wailsjs/go/wailsapp/App";',
      "export const ref = WailsApp;",
    ].join("\n"),
  );
  assertOnlyRestrictedRule(messages);
});

test("rejects runtime import from generated wailsjs runtime", async () => {
  const messages = await lintSnippet(
    [
      'import { EventsOn } from "../../wailsjs/runtime/runtime";',
      "export const fn = EventsOn;",
    ].join("\n"),
  );
  assertOnlyRestrictedRule(messages);
});

test("allows type-only imports from generated wailsjs", async () => {
  const messages = await lintSnippet(
    [
      'import type { wailsapp } from "../../wailsjs/go/models";',
      'import type * as WailsApp from "../../wailsjs/go/wailsapp/App";',
      "export type Options = wailsapp.ScreenshotExportOptionsDTO;",
      "export type Bindings = typeof WailsApp;",
    ].join("\n"),
  );
  assert.deepEqual(messages, []);
});

test("rejects runtime wailsjs import inside Vue SFC script setup", async () => {
  const messages = await lintSnippet(
    [
      '<script setup lang="ts">',
      'import { wailsapp } from "../../wailsjs/go/models";',
      "void wailsapp;",
      "</script>",
      "<template><div /></template>",
    ].join("\n"),
    "src/views/Sample.vue",
  );
  assertOnlyRestrictedRule(messages);
});
