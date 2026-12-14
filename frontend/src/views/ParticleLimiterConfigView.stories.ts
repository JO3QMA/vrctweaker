import type { Meta, StoryObj } from "@storybook/vue3-vite";
import ParticleLimiterConfigView from "./ParticleLimiterConfigView.vue";
import { withWailsApp } from "../stories/wailsDecorator";

const particleWails = {
  GetParticleLimiterSettings: () =>
    Promise.resolve({
      configExists: true,
      limiterEnabled: { value: true, isSet: false, default: true },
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
          value: 8000,
          isSet: true,
          default: 5000,
          min: 1,
          max: 10_000_000,
        },
      ],
    }),
  SaveParticleLimiterSettings: () => Promise.resolve(),
  ResetParticleLimiterKeys: () => Promise.resolve(),
  ResetAllParticleLimiterSettings: () => Promise.resolve(),
  CreateVRChatConfigForParticleLimiter: () => Promise.resolve(),
};

const meta = {
  title: "Views/ParticleLimiterConfigView",
  component: ParticleLimiterConfigView,
  tags: ["autodocs"],
  parameters: {
    layout: "fullscreen",
  },
} satisfies Meta<typeof ParticleLimiterConfigView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  decorators: [withWailsApp(particleWails)],
};
