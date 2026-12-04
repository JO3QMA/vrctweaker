import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { collectDependencyLicenses } from "./generate-licenses.mjs";

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");

test("collectDependencyLicenses includes direct dependencies and resolves under pnpm", () => {
  const { licenses, unresolvedRequired } = collectDependencyLicenses({
    frontendRoot,
  });
  assert.equal(
    unresolvedRequired.length,
    0,
    `unresolved required: ${unresolvedRequired.join(", ")}`,
  );
  assert.ok(
    Object.keys(licenses).some((key) => key.startsWith("dompurify@")),
    "expected dompurify in licenses output",
  );
  assert.ok(
    Object.keys(licenses).some((key) => key.startsWith("vue@")),
    "expected vue in licenses output",
  );
  const count = Object.keys(licenses).length;
  assert.ok(
    count >= 40 && count <= 80,
    `expected ~license-checker scale entry count, got ${count}`,
  );
});

test("collectDependencyLicenses writes nothing by itself", () => {
  const outPath = join(frontendRoot, "src/data/licenses.json");
  const hadFile = existsSync(outPath);
  const before = hadFile ? readFileSync(outPath, "utf8") : null;
  collectDependencyLicenses({ frontendRoot });
  if (hadFile) {
    assert.equal(readFileSync(outPath, "utf8"), before);
  }
});
