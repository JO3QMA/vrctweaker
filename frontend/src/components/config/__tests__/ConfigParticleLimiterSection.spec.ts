import { describe, it, expect } from "vitest";
import { mount } from "@vue/test-utils";
import ConfigParticleLimiterSection from "../ConfigParticleLimiterSection.vue";
import type { ParticleLimiterSettingsDTO } from "../../../wails/app";

const sample: ParticleLimiterSettingsDTO = {
  configExists: true,
  limiterEnabled: { value: true, isSet: true, default: false },
  fields: [
    {
      jsonKey: "ps_max_particles",
      value: 50000,
      isSet: true,
      default: 50000,
      min: 1,
      max: 10_000_000,
    },
    {
      jsonKey: "ps_max_systems",
      value: 200,
      isSet: false,
      default: 200,
      min: 1,
      max: 100_000,
    },
  ],
};

describe("ConfigParticleLimiterSection", () => {
  it("shows state badges and builds save dto", async () => {
    const wrapper = mount(ConfigParticleLimiterSection, {
      props: { expanded: true },
    });
    const exposed = wrapper.vm as unknown as {
      syncFromSettings: (d: ParticleLimiterSettingsDTO) => void;
      buildSaveDto: () => { intValues: Record<string, number> };
    };
    exposed.syncFromSettings(sample);
    await wrapper.vm.$nextTick();
    expect(wrapper.get('[data-testid="limiter-state-tag"]').text()).toContain(
      "ファイルで有効",
    );
    const dto = exposed.buildSaveDto();
    expect(dto.intValues.ps_max_particles).toBe(50000);
  });
});
