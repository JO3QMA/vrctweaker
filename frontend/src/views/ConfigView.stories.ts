import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import ja from "../i18n/locales/ja.json";
import ConfigView from "./ConfigView.vue";
import {
  UNITY_TEMP_NORMAL_AVAILABLE,
  withUnityTempJunctionWails,
} from "../stories/fixtures/unityTempJunctionWails";

const meta = {
  title: "Views/ConfigView",
  component: ConfigView,
  tags: ["autodocs"],
  parameters: {
    layout: "fullscreen",
  },
} satisfies Meta<typeof ConfigView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const UnityTempNormal: Story = {
  decorators: [withUnityTempJunctionWails(UNITY_TEMP_NORMAL_AVAILABLE)],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-junction"),
    ).toBeVisible();
    await expect(canvas.getByTestId("unity-temp-recheck-btn")).toBeVisible();
    const clearBtn = canvas.getByTestId("asset-cache-clear-btn");
    const unity = canvas.getByTestId("unity-temp-junction");
    expect(clearBtn.compareDocumentPosition(unity)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
  },
};

export const UnityTempBroken: Story = {
  decorators: [
    withUnityTempJunctionWails({
      ...UNITY_TEMP_NORMAL_AVAILABLE,
      kind: "broken",
      targetPath: "D:\\missing",
    }),
  ],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-status-path"),
    ).toHaveTextContent(
      ja.config.unityTempLinkTarget.replace("{path}", "D:\\missing"),
    );
  },
};
