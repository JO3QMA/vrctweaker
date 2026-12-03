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

export function formatDiskUsageError(
  err: unknown,
  t: (key: string) => string,
): string {
  const msg = err instanceof Error ? err.message : String(err);
  switch (msg) {
    case DiskUsageErr.PATH_MISSING:
      return t("config.diskUsage.errMissing");
    case DiskUsageErr.NOT_DIRECTORY:
      return t("config.diskUsage.errNotDir");
    case DiskUsageErr.PERMISSION:
      return t("config.diskUsage.errPermission");
    case DiskUsageErr.RESOLVE_FAILED:
      return t("config.diskUsage.errResolve");
    case DiskUsageErr.INVALID_KIND:
    case DiskUsageErr.FAILED:
    default:
      return t("config.diskUsage.errGeneric");
  }
}
