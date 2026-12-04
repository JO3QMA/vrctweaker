export type DiskUsageBarTone = "brand" | "warning" | "danger";

export function driveUsedBytes(total: number, free: number): number {
  return Math.max(0, total - free);
}

export function usagePercent(used: number, total: number): number {
  if (!Number.isFinite(used) || !Number.isFinite(total) || total <= 0) {
    return 0;
  }
  const raw = (used / total) * 100;
  return Math.min(100, Math.max(0, Math.round(raw * 10) / 10));
}

export function toneForDrivePercent(pct: number): DiskUsageBarTone {
  if (pct >= 95) return "danger";
  if (pct >= 90) return "warning";
  return "brand";
}

export function toneForCacheLimitPercent(pct: number): DiskUsageBarTone {
  if (pct >= 100) return "warning";
  return "brand";
}

export function elProgressStatus(
  tone: DiskUsageBarTone,
): "" | "warning" | "exception" {
  if (tone === "danger") return "exception";
  if (tone === "warning") return "warning";
  return "";
}

export function progressBarColor(tone: DiskUsageBarTone): string | undefined {
  if (tone === "brand") return "var(--color-brand)";
  return undefined;
}

/** UI label beside progress bars (always one decimal). */
export function formatPercentLabel(value: number): string {
  if (!Number.isFinite(value)) return "0.0%";
  return `${value.toFixed(1)}%`;
}
