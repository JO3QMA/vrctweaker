import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createMemoryHistory } from "vue-router";
import ParticleLimiterConfigView from "../ParticleLimiterConfigView.vue";
import { App } from "../../wails/app";
import type { ParticleLimiterSettingsDTO } from "../../wails/app";
import * as elFormValidate from "../../utils/elFormValidate";

const sampleSettings: ParticleLimiterSettingsDTO = {
  configExists: true,
  limiterEnabled: { value: true, isSet: true, default: false },
  fields: [
    {
      jsonKey: "ps_max_particles",
      value: 50000,
      isSet: false,
      default: 50000,
      min: 1,
      max: 10_000_000,
    },
    {
      jsonKey: "ps_max_emission",
      value: 5000,
      isSet: true,
      default: 5000,
      min: 1,
      max: 10_000_000,
    },
  ],
};

function mountView() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: "/config/particle-limiter",
        component: ParticleLimiterConfigView,
      },
    ],
  });
  return mount(ParticleLimiterConfigView, {
    global: { plugins: [router] },
  });
}

describe("ParticleLimiterConfigView", () => {
  beforeEach(() => {
    vi.spyOn(App, "getParticleLimiterSettings").mockResolvedValue(
      sampleSettings,
    );
    vi.spyOn(App, "saveParticleLimiterSettings").mockResolvedValue(undefined);
    vi.spyOn(App, "resetParticleLimiterKeys").mockResolvedValue(undefined);
  });

  it("shows restart notice and editor when config exists", async () => {
    const wrapper = mountView();
    await flushPromises();
    expect(
      wrapper.find('[data-testid="particle-limiter-restart-notice"]').exists(),
    ).toBe(true);
    expect(
      wrapper.find('[data-testid="particle-limiter-save-btn"]').exists(),
    ).toBe(true);
  });

  it("calls save with form values", async () => {
    const validateSpy = vi
      .spyOn(elFormValidate, "validateElForms")
      .mockResolvedValue(true);
    const wrapper = mountView();
    await flushPromises();
    await wrapper
      .get('[data-testid="particle-limiter-save-btn"]')
      .trigger("click");
    await flushPromises();
    expect(App.saveParticleLimiterSettings).toHaveBeenCalled();
    validateSpy.mockRestore();
  });

  it("resets a field via backend", async () => {
    const wrapper = mountView();
    await flushPromises();
    await wrapper
      .get('[data-testid="reset-ps_max_particles"]')
      .trigger("click");
    await flushPromises();
    expect(App.resetParticleLimiterKeys).toHaveBeenCalledWith([
      "ps_max_particles",
    ]);
  });
});
