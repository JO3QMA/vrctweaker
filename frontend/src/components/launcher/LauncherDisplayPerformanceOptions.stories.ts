import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LauncherDisplayPerformanceOptions from "./LauncherDisplayPerformanceOptions.vue";
import {
  launcherOptionsStoryArgs,
  renderLauncherOptions,
} from "./launcherOptionsStory";

const meta = {
  title: "Launcher/LauncherDisplayPerformanceOptions",
  component: LauncherDisplayPerformanceOptions,
  args: launcherOptionsStoryArgs(),
  parameters: {
    layout: "padded",
  },
} satisfies Meta<typeof LauncherDisplayPerformanceOptions>;

export default meta;
type Story = StoryObj<typeof meta>;

export const AllOff: Story = {
  render: renderLauncherOptions(LauncherDisplayPerformanceOptions),
};

export const SeveralEnabled: Story = {
  render: renderLauncherOptions(LauncherDisplayPerformanceOptions, {
    launchArgs: {
      screenWidth: 1920,
      screenHeight: 1080,
      monitor: 2,
      fps: 144,
      skipRegistry: true,
      processPriority: 1,
      profile: 0,
    },
    valueOptionsEnabled: {
      resolution: true,
      monitor: true,
      fps: true,
      processPriority: true,
      profile: true,
    },
  }),
};
