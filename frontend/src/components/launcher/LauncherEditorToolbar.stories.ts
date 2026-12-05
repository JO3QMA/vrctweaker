import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LauncherEditorToolbar from "./LauncherEditorToolbar.vue";

const meta = {
  title: "Launcher/LauncherEditorToolbar",
  component: LauncherEditorToolbar,
  tags: ["autodocs"],
  args: {
    isDirty: false,
  },
} satisfies Meta<typeof LauncherEditorToolbar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const UnsavedEdits: Story = {
  args: {
    isDirty: true,
  },
};
