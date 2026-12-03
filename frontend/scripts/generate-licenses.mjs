import { execSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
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

function repositoryFromInstallPath(installPath) {
  try {
    const pkg = JSON.parse(
      readFileSync(resolve(installPath, "package.json"), "utf8"),
    );
    return normalizeRepository(pkg.repository);
  } catch {
    return undefined;
  }
}

function homepageAsRepository(homepage) {
  if (!homepage) return undefined;
  const url = String(homepage).replace(/#.*$/, "");
  if (
    url.includes("github.com") ||
    url.includes("gitlab.com") ||
    url.includes("gitlab.")
  ) {
    return url;
  }
  return undefined;
}

const raw = execSync("pnpm licenses list --long --json", {
  cwd: frontendRoot,
  encoding: "utf8",
});

const byLicense = JSON.parse(raw);
const output = {};

for (const packages of Object.values(byLicense)) {
  for (const pkg of packages) {
    const installPath = pkg.paths?.[0];
    let repository = installPath
      ? repositoryFromInstallPath(installPath)
      : undefined;
    if (!repository) {
      repository = homepageAsRepository(pkg.homepage);
    }
    for (const version of pkg.versions) {
      const key = `${pkg.name}@${version}`;
      const entry = { licenses: pkg.license || "UNKNOWN" };
      if (repository) entry.repository = repository;
      output[key] = entry;
    }
  }
}

writeFileSync(
  resolve(frontendRoot, "src/data/licenses.json"),
  `${JSON.stringify(output, null, 2)}\n`,
);
