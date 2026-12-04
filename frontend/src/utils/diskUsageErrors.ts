/**
 * Must stay in sync with MsgDiskUsage* in internal/usecase/directory_disk_usage.go.
 */
export const DiskUsageErr = {
  INVALID_KIND: "disk usage invalid kind",
  PATH_MISSING: "disk usage path does not exist",
  NOT_DIRECTORY: "disk usage path is not a directory",
  PERMISSION: "disk usage permission denied",
  FAILED: "disk usage failed",
  RESOLVE_FAILED: "disk usage resolve failed",
} as const;

export type DiskUsagePanelKind = "cache" | "picture";

export function formatDiskUsageError(
  code: string,
  kind: DiskUsagePanelKind,
  resolvedPath: string,
  t: (key: string, args?: Record<string, unknown>) => string,
): string {
  const path = resolvedPath.trim();
  const fieldLabel =
    kind === "cache" ? t("config.cacheDir") : t("config.outputFolder");
  switch (code) {
    case DiskUsageErr.PATH_MISSING:
      return kind === "cache"
        ? t("config.diskUsage.errMissingCache", { path, fieldLabel })
        : t("config.diskUsage.errMissingPicture", { path, fieldLabel });
    case DiskUsageErr.NOT_DIRECTORY:
      return kind === "cache"
        ? t("config.diskUsage.errNotDirCache", { path, fieldLabel })
        : t("config.diskUsage.errNotDirPicture", { path, fieldLabel });
    case DiskUsageErr.PERMISSION:
      return kind === "cache"
        ? t("config.diskUsage.errPermissionCache", { path, fieldLabel })
        : t("config.diskUsage.errPermissionPicture", { path, fieldLabel });
    case DiskUsageErr.RESOLVE_FAILED:
      return t("config.diskUsage.errResolve");
    case DiskUsageErr.INVALID_KIND:
    case DiskUsageErr.FAILED:
    default:
      return t("config.diskUsage.errGeneric");
  }
}

/** Map Wails/rejected errors (pre-resolution failures) for tests and legacy paths. */
export function formatDiskUsageThrownError(
  err: unknown,
  kind: DiskUsagePanelKind,
  t: (key: string, args?: Record<string, unknown>) => string,
): string {
  const msg = err instanceof Error ? err.message : String(err);
  if (
    msg === DiskUsageErr.PATH_MISSING ||
    msg === DiskUsageErr.NOT_DIRECTORY ||
    msg === DiskUsageErr.PERMISSION
  ) {
    return t("config.diskUsage.errGeneric");
  }
  return formatDiskUsageError(msg, kind, "", t);
}
