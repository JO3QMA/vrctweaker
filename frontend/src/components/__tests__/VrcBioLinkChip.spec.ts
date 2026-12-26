import { describe, expect, it, vi, beforeEach } from "vitest";
import { mount } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import ja from "../../i18n/locales/ja.json";
import VrcBioLinkChip from "../VrcBioLinkChip.vue";
import * as openExternal from "@/utils/openExternalHttpUrl";
import { showToast } from "@/utils/showToast";

vi.mock("@/utils/openExternalHttpUrl", () => ({
  openValidatedExternalHttpUrl: vi.fn(),
}));

vi.mock("@/utils/showToast", () => ({
  showToast: {
    warning: vi.fn(),
    error: vi.fn(),
  },
}));

function mountChip(url: string) {
  const i18n = createI18n({
    legacy: false,
    locale: "ja",
    messages: { ja },
  });
  return mount(VrcBioLinkChip, {
    props: { url },
    global: { plugins: [i18n] },
  });
}

describe("VrcBioLinkChip", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("opens schemeless URLs as https", async () => {
    vi.mocked(openExternal.openValidatedExternalHttpUrl).mockResolvedValue(
      true,
    );
    const wrapper = mountChip("twitter.com/user");

    await wrapper.get("a").trigger("click");

    expect(openExternal.openValidatedExternalHttpUrl).toHaveBeenCalledWith(
      "https://twitter.com/user",
    );
    expect(wrapper.get("a").attributes("data-site")).toBe("twitter");
  });

  it("shows static chip for javascript URLs", () => {
    const wrapper = mountChip("javascript:alert(1)");
    expect(wrapper.find("a").exists()).toBe(false);
    expect(wrapper.find('[data-testid="bio-link-chip-text"]').exists()).toBe(
      true,
    );
  });

  it("shows warning toast when open returns false", async () => {
    vi.mocked(openExternal.openValidatedExternalHttpUrl).mockResolvedValue(
      false,
    );
    const wrapper = mountChip("https://example.com/");
    await wrapper.get("a").trigger("click");
    await vi.waitFor(() => {
      expect(showToast.warning).toHaveBeenCalled();
    });
  });

  it("shows error toast when open throws", async () => {
    vi.mocked(openExternal.openValidatedExternalHttpUrl).mockRejectedValue(
      new Error("unavailable"),
    );
    const wrapper = mountChip("https://example.com/");
    await wrapper.get("a").trigger("click");
    await vi.waitFor(() => {
      expect(showToast.error).toHaveBeenCalled();
    });
  });
});
