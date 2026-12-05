import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LauncherResolutionOption from "./LauncherResolutionOption.vue";
import {
  launcherOptionsStoryArgs,
  renderLauncherOptions,
} from "./launcherOptionsStory";

const meta = {
  title: "Launcher/LauncherResolutionOption",
  component: LauncherResolutionOption,
  args: launcherOptionsStoryArgs(),
  parameters: {
    layout: "padded",
  },
} satisfies Meta<typeof LauncherResolutionOption>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Disabled: Story = {
  render: renderLauncherOptions(LauncherResolutionOption),
};

export const FhdPreset: Story = {
  render: renderLauncherOptions(LauncherResolutionOption, {
    valueOptionsEnabled: { resolution: true },
    launchArgs: { screenWidth: 1920, screenHeight: 1080 },
    resolutionPreset: "FHD",
  }),
};

export const Manual: Story = {
  render: renderLauncherOptions(LauncherResolutionOption, {
    valueOptionsEnabled: { resolution: true },
    launchArgs: { screenWidth: 2560, screenHeight: 1080 },
    resolutionPreset: "custom",
  }),
};
