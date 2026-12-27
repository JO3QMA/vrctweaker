import { mount, flushPromises } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import { describe, expect, it, vi, beforeEach } from "vitest";
import OscHubView from "../OscHubView.vue";
import en from "../../i18n/locales/en.json";

const mockGetOscHubSettings = vi.fn();
const mockGetOscHubStatus = vi.fn();
const mockStartOscHub = vi.fn();
const mockStopOscHub = vi.fn();

vi.mock("../../wails/app", () => ({
  App: {
    getOscHubSettings: (...args: unknown[]) => mockGetOscHubSettings(...args),
    getOscHubStatus: (...args: unknown[]) => mockGetOscHubStatus(...args),
    startOscHub: (...args: unknown[]) => mockStartOscHub(...args),
    stopOscHub: (...args: unknown[]) => mockStopOscHub(...args),
    setOscHubSettings: vi.fn(),
    openExternalURL: vi.fn(),
    oscHubHostIsValid: vi.fn(async (host: string) => {
      const h = String(host).trim();
      if (!h || (h.includes(".") === false && !h.includes(":"))) return false;
      return (
        /^(\d{1,3}\.){3}\d{1,3}$/.test(h) ||
        h === "localhost" ||
        h.includes(":")
      );
    }),
    oscHubHostIsLoopback: vi.fn(async (host: string) => {
      const h = String(host).trim().toLowerCase();
      return h === "localhost" || h.startsWith("127.") || h === "::1";
    }),
  },
}));

vi.mock("../../wails/runtime", () => ({
  getRuntime: () => ({ EventsOn: vi.fn(() => vi.fn()) }),
}));

function mountView() {
  const i18n = createI18n({ legacy: false, locale: "en", messages: { en } });
  return mount(OscHubView, {
    global: { plugins: [i18n] },
  });
}

describe("OscHubView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGetOscHubSettings.mockResolvedValue({
      listenHost: "127.0.0.1",
      listenPort: 9001,
      autoStart: false,
      targets: [
        {
          id: "1",
          name: "App",
          host: "127.0.0.1",
          port: 9002,
          enabled: true,
        },
      ],
    });
    mockGetOscHubStatus.mockResolvedValue({
      running: false,
      listenHost: "127.0.0.1",
      listenPort: 9001,
      listenAddress: "127.0.0.1:9001",
      packetsReceived: 0,
      packetsForwarded: 0,
      targets: [],
    });
  });

  it("renders idle status and starts the hub", async () => {
    mockStartOscHub.mockResolvedValue(undefined);
    mockGetOscHubStatus
      .mockResolvedValueOnce({
        running: false,
        listenHost: "127.0.0.1",
        listenPort: 9001,
        listenAddress: "127.0.0.1:9001",
        packetsReceived: 0,
        packetsForwarded: 0,
        targets: [],
      })
      .mockResolvedValueOnce({
        running: true,
        listenHost: "127.0.0.1",
        listenPort: 9001,
        listenAddress: "127.0.0.1:9001",
        packetsReceived: 1,
        packetsForwarded: 1,
        targets: [],
      });

    const wrapper = mountView();
    await flushPromises();

    expect(wrapper.get('[data-testid="osc-hub-listen-address"]').text()).toBe(
      "127.0.0.1:9001",
    );

    await wrapper.get('[data-testid="osc-hub-toggle-btn"]').trigger("click");
    await flushPromises();

    expect(mockStartOscHub).toHaveBeenCalled();
  });

  it("shows runtime error when start fails with port in use", async () => {
    mockStartOscHub.mockRejectedValue(new Error("oscHubPortInUse"));
    const wrapper = mountView();
    await flushPromises();

    await wrapper.get('[data-testid="osc-hub-toggle-btn"]').trigger("click");
    await flushPromises();

    expect(
      wrapper.get('[data-testid="osc-hub-runtime-error"]').text(),
    ).toContain("listen port");
    expect(
      wrapper.get('[data-testid="osc-hub-status-badge"]').text(),
    ).toContain("Error");
  });

  it("uses neutral badge when idle without errors", async () => {
    const wrapper = mountView();
    await flushPromises();
    const badge = wrapper.get('[data-testid="osc-hub-status-badge"]');
    expect(badge.text()).toContain("Stopped");
    expect(badge.text()).toContain("○");
    expect(badge.classes()).toContain("vt-tag--neutral");
  });

  it("does not show a LAN bind warning for a stored non-loopback listen host", async () => {
    mockGetOscHubSettings.mockResolvedValue({
      listenHost: "0.0.0.0",
      listenPort: 9001,
      autoStart: false,
      targets: [],
    });
    const wrapper = mountView();
    await flushPromises();

    expect(
      wrapper.find('[data-testid="osc-hub-listen-host-lan-warning"]').exists(),
    ).toBe(false);
    expect(
      (
        wrapper.get('[data-testid="osc-hub-listen-host"]')
          .element as HTMLInputElement
      ).value,
    ).toBe("0.0.0.0");
  });

  it("disables save while the hub is running", async () => {
    mockGetOscHubStatus.mockResolvedValue({
      running: true,
      listenHost: "127.0.0.1",
      listenPort: 9001,
      listenAddress: "127.0.0.1:9001",
      packetsReceived: 1,
      packetsForwarded: 2,
      targets: [],
    });
    const wrapper = mountView();
    await flushPromises();

    const save = wrapper.get('[data-testid="osc-hub-save-btn"]');
    expect(save.attributes("disabled")).toBeDefined();
    expect(
      wrapper.get('[data-testid="osc-hub-settings-locked-note"]').text(),
    ).toContain("only be changed while stopped");
  });
});
