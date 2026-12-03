const BYTES_PER_GB = 1_000_000_000;

export function formatGbAmount(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "0";
  const gb = bytes / BYTES_PER_GB;
  if (gb >= 100) return String(Math.round(gb));
  return gb.toFixed(1);
}
