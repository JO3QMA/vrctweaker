import type { Decorator, Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import ja from "../i18n/locales/ja.json";
import LocalPlayerModerationsView from "./LocalPlayerModerationsView.vue";
import { withRouter } from "../stories/wailsDecorator";
import { withAvatarModerationsWails } from "../stories/fixtures/avatarModerationsWails";

const meta = {
  title: "Views/LocalPlayerModerationsView",
  component: LocalPlayerModerationsView,
  tags: ["autodocs"],
  parameters: {
    layout: "fullscreen",
  },
  decorators: [
    withRouter({ name: "avatar-moderations" }),
    withAvatarModerationsWails(),
  ],
} satisfies Meta<typeof LocalPlayerModerationsView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithEntries: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("avatar-moderations-table"),
    ).toBeVisible();
    await expect(canvas.getByText("Cached Friend")).toBeVisible();
    await expect(
      canvas.getByText(ja.avatarModerations.opaqueLine),
    ).toBeVisible();
  },
};

export const VRChatRunning: Story = {
  parameters: {
    avatarModerations: {
      status: { vrchatRunning: true },
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("avatar-moderations-vrchat-running"),
    ).toBeVisible();
  },
};

export const EmptyList: Story = {
  parameters: {
    avatarModerations: {
      accounts: [
        {
          accountUserId: "usr_11111111-2222-3333-4444-555555555555",
          fileName:
            "usr_11111111-2222-3333-4444-555555555555-show-hide-user.vrcset",
          entryCount: 0,
        },
      ],
      entries: [],
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByText(ja.avatarModerations.empty),
    ).toBeVisible();
  },
};

export const UnsupportedPlatform: Story = {
  parameters: {
    avatarModerations: {
      status: { supported: false },
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("avatar-moderations-unsupported"),
    ).toBeVisible();
  },
};

function narrowFrameDecorator(widthPx: number): Decorator {
  return (story) => ({
    components: { story },
    template: `<div style="width: ${widthPx}px; height: 720px; margin: 0 auto"><story /></div>`,
  });
}

export const Desktop1280: Story = {
  decorators: [narrowFrameDecorator(1280)],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("avatar-moderations-table"),
    ).toBeVisible();
  },
};

export const Narrow768: Story = {
  decorators: [narrowFrameDecorator(768)],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("avatar-moderations-table"),
    ).toBeVisible();
  },
};
