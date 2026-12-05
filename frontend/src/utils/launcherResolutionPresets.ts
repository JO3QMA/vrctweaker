/** Launcher の解像度プリセット（プリセット選択 + 手動設定のパターン）。 */
export type ResolutionPreset = "HD" | "FHD" | "WQHD" | "4K" | "custom";

export interface PresetResolution {
  width: number;
  height: number;
}

export const LAUNCHER_RESOLUTION_PRESETS: Record<string, PresetResolution> = {
  HD: { width: 1280, height: 720 },
  FHD: { width: 1920, height: 1080 },
  WQHD: { width: 2560, height: 1440 },
  "4K": { width: 3840, height: 2160 },
};

/** 現在の幅・高さがどのプリセットに該当するか（該当しなければ custom）。 */
export function detectResolutionPreset(
  width: number,
  height: number,
): ResolutionPreset {
  for (const [key, val] of Object.entries(LAUNCHER_RESOLUTION_PRESETS)) {
    if (val.width === width && val.height === height) {
      return key as ResolutionPreset;
    }
  }
  return "custom";
}
