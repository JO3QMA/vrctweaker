import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LauncherIk20Options from "./LauncherIk20Options.vue";
import {
  launcherOptionsStoryArgs,
  renderLauncherOptions,
} from "./launcherOptionsStory";

const meta = {
  title: "Launcher/LauncherIk20Options",
  component: LauncherIk20Options,
  args: launcherOptionsStoryArgs(),
  parameters: {
    layout: "padded",
  },
} satisfies Meta<typeof LauncherIk20Options>;

export default meta;
type Story = StoryObj<typeof meta>;

export const AllOff: Story = {
  render: renderLauncherOptions(LauncherIk20Options),
};

export const SeveralEnabled: Story = {
  render: renderLauncherOptions(LauncherIk20Options, {
    launchArgs: {
      customArmRatio: 0.4537,
      disableShoulderTracking: true,
      calibrationRange: 0.6,
    },
    valueOptionsEnabled: {
      customArmRatio: true,
      calibrationRange: true,
    },
  }),
};
