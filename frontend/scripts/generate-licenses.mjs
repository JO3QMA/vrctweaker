import { createRequire } from "node:module";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");

function normalizeRepository(repository) {
  if (!repository) return undefined;
  let value = typeof repository === "object" ? repository.url : repository;
  if (!value) return undefined;
  value = String(value).trim();
  if (value.startsWith("git+")) value = value.slice(4);
  if (value.endsWith(".git")) value = value.slice(0, -4);
  if (value.startsWith("git://")) value = `https://${value.slice(6)}`;
  if (value.startsWith("git@github.com:")) {
    value = `https://github.com/${value.slice("git@github.com:".length)}`;
  }
  return value;
}

function canonicalRepositoryUrl(repository) {
  if (!repository) return undefined;
  const normalized = normalizeRepository(repository) ?? repository;
  try {
    const parsed = new URL(String(normalized));
    if (parsed.hostname === "github.com") {
      const [owner, repo] = parsed.pathname.split("/").filter(Boolean);
      if (owner && repo) {
        return `https://github.com/${owner}/${repo}`;
      }
    }
    if (parsed.hostname === "gitlab.com") {
      const segments = parsed.pathname.split("/").filter(Boolean);
      if (segments.length >= 2) {
        return `https://gitlab.com/${segments[0]}/${segments[1]}`;
      }
    }
  } catch {
    return normalized;
  }
  return normalized;
}

function resolvePackageDirOnDisk(root, packageName) {
  const segments = packageName.split("/");
  const candidate = packageName.startsWith("@")
    ? join(root, "node_modules", segments[0], segments[1])
    : join(root, "node_modules", packageName);
  if (existsSync(join(candidate, "package.json"))) {
    return resolve(candidate);
  }
  return null;
}

function resolvePackageDir(baseRequire, root, packageName) {
  try {
    const entry = baseRequire.resolve(packageName);
    let dir = resolve(dirname(entry));
    for (let depth = 0; depth < 12; depth += 1) {
      if (existsSync(join(dir, "package.json"))) {
        return dir;
      }
      const next = dirname(dir);
      if (next === dir) {
        break;
      }
      dir = next;
    }
  } catch {
    // package.json "exports" may block resolver.resolve (e.g. dompurify).
  }
  return resolvePackageDirOnDisk(root, packageName);
}

function readPackageLicense(pkg) {
  if (typeof pkg.license === "string") {
    return pkg.license;
  }
  if (pkg.license?.type) {
    return pkg.license.type;
  }
  return "UNKNOWN";
}

/**
 * @param {{ frontendRoot?: string }} [options]
 */
export function collectDependencyLicenses(options = {}) {
  const root = options.frontendRoot ?? frontendRoot;
  const baseRequire = createRequire(resolve(root, "package.json"));
  const rootPkg = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));
  const rootDirectDeps = new Set([
    ...Object.keys(rootPkg.dependencies ?? {}),
    ...Object.keys(rootPkg.devDependencies ?? {}),
  ]);
  /** @type {string[]} */
  const queue = [];
  /** package name — dedupe BFS visits (license-checker style) */
  const seen = new Set();
  const output = {};
  const unresolvedRequired = [];

  for (const section of [
    rootPkg.dependencies ?? {},
    rootPkg.devDependencies ?? {},
  ]) {
    for (const name of Object.keys(section)) {
      queue.push(name);
    }
  }

  while (queue.length > 0) {
    const packageName = queue.shift();
    if (seen.has(packageName)) {
      continue;
    }
    seen.add(packageName);

    const dir = resolvePackageDir(baseRequire, root, packageName);
    if (!dir) {
      if (rootDirectDeps.has(packageName)) {
        unresolvedRequired.push(packageName);
      }
      continue;
    }

    let pkg;
    try {
      pkg = JSON.parse(readFileSync(join(dir, "package.json"), "utf8"));
    } catch (error) {
      console.warn(
        `generate-licenses: failed to read package.json for ${packageName}: ${error}`,
      );
      if (rootDirectDeps.has(packageName)) {
        unresolvedRequired.push(packageName);
      }
      continue;
    }

    const key = `${pkg.name}@${pkg.version}`;
    const entry = { licenses: readPackageLicense(pkg) };
    const repository = canonicalRepositoryUrl(pkg.repository);
    if (repository) {
      entry.repository = repository;
    }
    output[key] = entry;

    for (const deps of [
      pkg.dependencies ?? {},
      pkg.optionalDependencies ?? {},
    ]) {
      for (const dep of Object.keys(deps)) {
        queue.push(dep);
      }
    }
  }

  return { licenses: output, unresolvedRequired };
}

function main() {
  const outDir = join(frontendRoot, "src", "data");
  const outPath = join(outDir, "licenses.json");

  let result;
  try {
    result = collectDependencyLicenses();
  } catch (error) {
    console.error(
      `generate-licenses: failed to collect dependency licenses: ${error}`,
    );
    process.exitCode = 1;
    return;
  }

  const { licenses, unresolvedRequired } = result;
  const keys = Object.keys(licenses);
  const unknownCount = keys.filter(
    (key) => licenses[key].licenses === "UNKNOWN",
  ).length;

  if (unresolvedRequired.length > 0) {
    console.error(
      `generate-licenses: could not resolve ${unresolvedRequired.length} required package(s): ${unresolvedRequired.slice(0, 20).join(", ")}${unresolvedRequired.length > 20 ? ", …" : ""}`,
    );
    process.exitCode = 1;
    return;
  }

  if (unknownCount > 0) {
    console.warn(
      `generate-licenses: ${unknownCount} package(s) have UNKNOWN license (of ${keys.length})`,
    );
  }

  try {
    mkdirSync(outDir, { recursive: true });
    writeFileSync(outPath, `${JSON.stringify(licenses, null, 2)}\n`);
  } catch (error) {
    console.error(`generate-licenses: failed to write ${outPath}: ${error}`);
    process.exitCode = 1;
    return;
  }

  console.warn(
    `generate-licenses: wrote ${keys.length} entries to src/data/licenses.json`,
  );
}

const isMain =
  process.argv[1] &&
  fileURLToPath(import.meta.url) === resolve(process.argv[1]);
if (isMain) {
  main();
}
