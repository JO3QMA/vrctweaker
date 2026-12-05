import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LauncherPrimaryLaunchOptions from "./LauncherPrimaryLaunchOptions.vue";
import {
  launcherOptionsStoryArgs,
  renderLauncherOptions,
} from "./launcherOptionsStory";

const meta = {
  title: "Launcher/LauncherPrimaryLaunchOptions",
  component: LauncherPrimaryLaunchOptions,
  args: launcherOptionsStoryArgs(),
  parameters: {
    layout: "padded",
  },
} satisfies Meta<typeof LauncherPrimaryLaunchOptions>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: renderLauncherOptions(LauncherPrimaryLaunchOptions),
};

export const DesktopWindowedWithCustomArgs: Story = {
  render: renderLauncherOptions(LauncherPrimaryLaunchOptions, {
    launchArgs: { noVr: true, screenMode: "windowed" },
  }),
};
