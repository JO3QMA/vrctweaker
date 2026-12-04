import { describe, it, expect } from "vitest";
import { createI18n } from "vue-i18n";
import ja from "../../i18n/locales/ja.json";
import {
  DiskUsageErr,
  formatDiskUsageError,
  formatDiskUsageThrownError,
} from "../diskUsageErrors";

const i18n = createI18n({
  legacy: false,
  locale: "ja",
  messages: { ja },
});

describe("formatDiskUsageError", () => {
  const t = i18n.global.t;

  it("includes path and picture action for missing directory", () => {
    const path = "C:\\Pictures\\VRChat";
    const msg = formatDiskUsageError(
      DiskUsageErr.PATH_MISSING,
      "picture",
      path,
      t,
    );
    expect(msg).toContain(path);
    expect(msg).toContain(t("config.outputFolder"));
  });

  it("includes path and cache action for missing directory", () => {
    const path = "C:\\VRChat\\Cache";
    const msg = formatDiskUsageError(
      DiskUsageErr.PATH_MISSING,
      "cache",
      path,
      t,
    );
    expect(msg).toContain(path);
    expect(msg).toContain(t("config.cacheDir"));
  });

  it("falls back to generic when thrown path errors lack resolved path", () => {
    const msg = formatDiskUsageThrownError(
      new Error(DiskUsageErr.PATH_MISSING),
      "cache",
      t,
    );
    expect(msg).toBe(t("config.diskUsage.errGeneric"));
    expect(msg).not.toMatch(/：\s*。/);
  });

  it("formats permission with path for picture", () => {
    const path = "D:\\Photos";
    const msg = formatDiskUsageError(
      DiskUsageErr.PERMISSION,
      "picture",
      path,
      t,
    );
    expect(msg).toContain(path);
    expect(msg).toMatch(/権限|読み取る/);
  });
});
