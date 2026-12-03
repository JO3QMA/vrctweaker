import { createRequire } from "node:module";
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const requireFromFrontend = createRequire(join(frontendRoot, "package.json"));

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

function canonicalRepositoryUrl(url) {
  if (!url) return undefined;
  const normalized = normalizeRepository(url) ?? url;
  try {
    const parsed = new URL(normalized);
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

function resolvePackageDir(packageName) {
  try {
    const pkgJsonPath = requireFromFrontend.resolve(
      `${packageName}/package.json`,
    );
    return dirname(pkgJsonPath);
  } catch {
    return null;
  }
}

function collectDependencyLicenses() {
  const rootPkg = JSON.parse(
    readFileSync(join(frontendRoot, "package.json"), "utf8"),
  );
  const queue = [];
  const seen = new Set();
  const output = {};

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

    const dir = resolvePackageDir(packageName);
    if (!dir) {
      continue;
    }

    let pkg;
    try {
      pkg = JSON.parse(readFileSync(join(dir, "package.json"), "utf8"));
    } catch {
      continue;
    }

    const key = `${pkg.name}@${pkg.version}`;
    const entry = {
      licenses:
        typeof pkg.license === "string"
          ? pkg.license
          : (pkg.license?.type ?? "UNKNOWN"),
    };
    const repository = canonicalRepositoryUrl(
      normalizeRepository(pkg.repository),
    );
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

  return output;
}

const licenses = collectDependencyLicenses();
writeFileSync(
  resolve(frontendRoot, "src/data/licenses.json"),
  `${JSON.stringify(licenses, null, 2)}\n`,
);
