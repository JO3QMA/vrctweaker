import type { Meta, StoryObj } from "@storybook/vue3-vite";
import type { LaunchProfileDTO } from "../../wails/app";
import { sampleLaunchProfiles } from "../../stories/fixtures/launcher";
import LauncherProfileSidebar from "./LauncherProfileSidebar.vue";

const twoProfiles: LaunchProfileDTO[] = [
  ...sampleLaunchProfiles,
  {
    id: "story-profile-2",
    name: "Storybook VR用",
    arguments: "",
    isDefault: false,
  },
];

const meta = {
  title: "Launcher/LauncherProfileSidebar",
  component: LauncherProfileSidebar,
  tags: ["autodocs"],
  args: {
    profiles: twoProfiles,
    selectedId: "story-profile-1",
    dirtyProfileId: null,
    open: true,
  },
  parameters: {
    layout: "padded",
  },
} satisfies Meta<typeof LauncherProfileSidebar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const UnsavedEdits: Story = {
  args: {
    dirtyProfileId: "story-profile-1",
  },
};
