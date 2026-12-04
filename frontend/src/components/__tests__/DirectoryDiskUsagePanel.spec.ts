import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import DirectoryDiskUsagePanel from "../DirectoryDiskUsagePanel.vue";
import { App } from "../../wails/app";
import { DiskUsageErr } from "../../utils/diskUsageErrors";

const sampleDto = {
  resolvedPath: "/tmp/cache",
  directoryBytes: 12_400_000_000,
  limitBytes: 30_000_000_000,
  volumeTotalBytes: 500_000_000_000,
  volumeFreeBytes: 142_000_000_000,
};

describe("DirectoryDiskUsagePanel", () => {
  beforeEach(() => {
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue(sampleDto);
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("shows loading then cache bars", async () => {
    const wrapper = mount(DirectoryDiskUsagePanel, {
      props: { kind: "cache" },
    });
    expect(wrapper.find("[data-testid='disk-usage-loading']").exists()).toBe(
      true,
    );
    await flushPromises();
    expect(
      wrapper.find("[data-testid='disk-usage-cache-limit']").exists(),
    ).toBe(true);
    expect(wrapper.find("[data-testid='disk-usage-drive']").exists()).toBe(
      true,
    );
    const pct = wrapper.find('[data-testid="drive-pct-cache"]').text();
    expect(pct).toMatch(/%$/);
  });

  it("shows picture size without limit bar", async () => {
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      ...sampleDto,
      limitBytes: undefined,
    });
    const wrapper = mount(DirectoryDiskUsagePanel, {
      props: { kind: "picture" },
    });
    await flushPromises();
    expect(
      wrapper.find("[data-testid='disk-usage-picture-size']").exists(),
    ).toBe(true);
    expect(
      wrapper.find("[data-testid='disk-usage-cache-limit']").exists(),
    ).toBe(false);
  });

  it("calls getVRChatConfigDiskUsage with panel kind", async () => {
    const spy = vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      resolvedPath: "/tmp/cache",
      directoryBytes: 1,
      limitBytes: 30_000_000_000,
      volumeTotalBytes: 100,
      volumeFreeBytes: 50,
    });
    mount(DirectoryDiskUsagePanel, { props: { kind: "cache" } });
    await flushPromises();
    expect(spy).toHaveBeenCalledWith("cache");

    spy.mockClear();
    mount(DirectoryDiskUsagePanel, { props: { kind: "picture" } });
    await flushPromises();
    expect(spy).toHaveBeenCalledWith("picture");
  });

  it("shows drive stats on volume error when directory bytes exist", async () => {
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      resolvedPath: "/tmp/cache",
      directoryBytes: 12_400_000_000,
      limitBytes: 30_000_000_000,
      volumeTotalBytes: 500_000_000_000,
      volumeFreeBytes: 142_000_000_000,
      error: DiskUsageErr.FAILED,
    });
    const wrapper = mount(DirectoryDiskUsagePanel, {
      props: { kind: "cache" },
    });
    await flushPromises();
    expect(
      wrapper.find('[data-testid="disk-usage-error-cache"]').exists(),
    ).toBe(true);
    expect(wrapper.find('[data-testid="disk-usage-drive"]').exists()).toBe(
      true,
    );
  });

  it("hides drive bar when volume total is zero", async () => {
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      ...sampleDto,
      volumeTotalBytes: 0,
      volumeFreeBytes: 0,
    });
    const wrapper = mount(DirectoryDiskUsagePanel, {
      props: { kind: "cache" },
    });
    await flushPromises();
    expect(wrapper.find('[data-testid="disk-usage-drive"]').exists()).toBe(
      false,
    );
  });

  it("shows error with resolved path and refresh tooltip", async () => {
    const path = "C:\\VRChat\\Cache-WindowsPlayer";
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      resolvedPath: path,
      directoryBytes: 0,
      limitBytes: 30_000_000_000,
      volumeTotalBytes: 0,
      volumeFreeBytes: 0,
      error: DiskUsageErr.PATH_MISSING,
    });
    const wrapper = mount(DirectoryDiskUsagePanel, {
      props: { kind: "cache" },
    });
    await flushPromises();
    expect(
      wrapper.find('[data-testid="disk-usage-resolved-path-cache"]').text(),
    ).toContain(path);
    expect(
      wrapper.find('[data-testid="disk-usage-refresh-tooltip-cache"]').exists(),
    ).toBe(true);
    const alert = wrapper.find('[data-testid="disk-usage-error-cache"]');
    expect(alert.exists()).toBe(true);
    expect(alert.text()).toContain(path);
    expect(alert.text()).toMatch(/キャッシュディレクトリ/);
    expect(
      wrapper.find('[data-testid="disk-usage-refresh-cache"]').exists(),
    ).toBe(true);
  });
});
