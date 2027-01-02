import type { Decorator } from "@storybook/vue3-vite";
import { withWailsApp } from "../wailsDecorator";

export type UnityTempJunctionStoryStatus = {
  supported: boolean;
  kind: string;
  tempPath: string;
  targetPath: string;
  candidatePath: string;
  available: boolean;
  unavailableReason: string;
  vrchatRunning: boolean;
};

export const UNITY_TEMP_NORMAL_AVAILABLE: UnityTempJunctionStoryStatus = {
  supported: true,
  kind: "normal",
  tempPath: "C:\\Users\\example\\AppData\\LocalLow\\Unity\\Temp",
  targetPath: "",
  candidatePath: "D:\\VRChatTweaker\\UnityTemp",
  available: true,
  unavailableReason: "",
  vrchatRunning: false,
};

export function withUnityTempJunctionWails(
  status: UnityTempJunctionStoryStatus = UNITY_TEMP_NORMAL_AVAILABLE,
): Decorator {
  return withWailsApp({
    GetUnityTempJunctionStatus: async () => status,
    CreateUnityTempJunction: async () => undefined,
    RemoveUnityTempJunction: async () => undefined,
    VRChatConfigExists: async () => true,
    GetVRChatConfig: async () => ({
      cameraResWidth: 1920,
      cameraResHeight: 1080,
      screenshotResWidth: 1920,
      screenshotResHeight: 1080,
      pictureOutputFolder: "",
      pictureOutputSplitByDate: true,
      fpvSteadycamFov: 50,
      cacheDirectory: "D:\\VRChat\\Cache",
      cacheSize: 30,
      cacheExpiryDelay: 30,
      disableRichPresence: false,
      particleLimiter: {
        configExists: true,
        limiterEnabled: { value: false, isSet: false, default: false },
        fields: [],
      },
      particleSave: {
        limiterEnabled: false,
        intValues: {},
        resetKeys: [],
      },
    }),
    GetVRChatConfigDiskUsage: async () => ({
      resolvedPath: "D:\\VRChat\\Cache",
      directoryBytes: 0,
      volumeTotalBytes: 0,
      volumeFreeBytes: 0,
    }),
    GetParticleLimiterSettings: async () => ({
      configExists: true,
      limiterEnabled: { value: false, isSet: false, default: false },
      fields: [],
    }),
  });
}
