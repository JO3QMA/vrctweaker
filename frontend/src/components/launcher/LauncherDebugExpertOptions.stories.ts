import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { withWailsApp } from "../../stories/wailsDecorator";
import LauncherDebugExpertOptions from "./LauncherDebugExpertOptions.vue";
import {
  launcherOptionsStoryArgs,
  renderLauncherOptions,
} from "./launcherOptionsStory";

const meta = {
  title: "Launcher/LauncherDebugExpertOptions",
  component: LauncherDebugExpertOptions,
  args: launcherOptionsStoryArgs(),
  parameters: {
    layout: "padded",
  },
  decorators: [
    withWailsApp({
      GetLogicalProcessorCount: () => Promise.resolve(16),
    }),
  ],
} satisfies Meta<typeof LauncherDebugExpertOptions>;

export default meta;
type Story = StoryObj<typeof meta>;

export const AllOff: Story = {
  render: renderLauncherOptions(LauncherDebugExpertOptions),
};

export const SeveralEnabled: Story = {
  render: renderLauncherOptions(
    LauncherDebugExpertOptions,
    {
      launchArgs: {
        enableDebugGui: true,
        watchWorlds: true,
        videoDecoding: "software",
        midi: "device1",
        ignoreTrackers: "serial1",
        osc: "9000:127.0.0.1:9001",
        affinity: "FFFF",
      },
      valueOptionsEnabled: {
        midi: true,
        ignoreTrackers: true,
        osc: true,
        affinity: true,
      },
    },
    { profileKey: "story-profile-1" },
  ),
};
