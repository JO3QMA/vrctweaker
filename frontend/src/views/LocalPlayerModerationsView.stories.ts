import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LocalPlayerModerationsView from "./LocalPlayerModerationsView.vue";
import { withRouter, withWailsApp } from "../stories/wailsDecorator";
import {
  sampleModerationAccounts,
  sampleModerationEntries,
  sampleModerationStatus,
} from "../stories/fixtures/avatarModerationsWails";

const meta: Meta<typeof LocalPlayerModerationsView> = {
  title: "Views/LocalPlayerModerationsView",
  component: LocalPlayerModerationsView,
  decorators: [
    withRouter({ name: "avatar-moderations" }),
    withWailsApp({
      GetLocalPlayerModerationStatus: () =>
        Promise.resolve(sampleModerationStatus),
      ListLocalPlayerModerationAccounts: () =>
        Promise.resolve(sampleModerationAccounts),
      ListLocalPlayerModerationEntries: () =>
        Promise.resolve(sampleModerationEntries),
      GetSelfProfile: () =>
        Promise.resolve({
          vrcUserId: sampleModerationAccounts[0].accountUserId,
          displayName: "Local Account",
        }),
    }),
  ],
  parameters: { layout: "fullscreen" },
};

export default meta;
type Story = StoryObj<typeof LocalPlayerModerationsView>;

export const Default: Story = {};
