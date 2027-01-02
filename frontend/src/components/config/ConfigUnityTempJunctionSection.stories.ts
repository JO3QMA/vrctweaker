import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import ja from "../../i18n/locales/ja.json";
import ConfigUnityTempJunctionSection from "./ConfigUnityTempJunctionSection.vue";
import {
  UNITY_TEMP_NORMAL_AVAILABLE,
  withUnityTempJunctionWails,
} from "../../stories/fixtures/unityTempJunctionWails";

const meta = {
  title: "Config/ConfigUnityTempJunctionSection",
  component: ConfigUnityTempJunctionSection,
  tags: ["autodocs"],
} satisfies Meta<typeof ConfigUnityTempJunctionSection>;

export default meta;
type Story = StoryObj<typeof meta>;

export const NormalAvailable: Story = {
  decorators: [withUnityTempJunctionWails()],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-junction"),
    ).toBeVisible();
    await expect(canvas.getByTestId("unity-temp-create-btn")).toBeEnabled();
  },
};

export const SameDriveUnavailable: Story = {
  decorators: [
    withUnityTempJunctionWails({
      ...UNITY_TEMP_NORMAL_AVAILABLE,
      available: false,
      unavailableReason: "same_drive",
      candidatePath: "",
    }),
  ],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-unavailable-reason"),
    ).toHaveTextContent(ja.config.unityTempUnavailable);
    await expect(canvas.getByTestId("unity-temp-create-btn")).toBeDisabled();
    await expect(canvas.getByTestId("unity-temp-recheck-btn")).toBeEnabled();
  },
};

export const JunctionSet: Story = {
  decorators: [
    withUnityTempJunctionWails({
      ...UNITY_TEMP_NORMAL_AVAILABLE,
      kind: "junction",
      targetPath: "D:\\VRChatTweaker\\UnityTemp",
    }),
  ],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-remove-btn"),
    ).toBeVisible();
    await expect(
      canvas.getByTestId("unity-temp-status-path"),
    ).toHaveTextContent(
      ja.config.unityTempLinkTarget.replace(
        "{path}",
        "D:\\VRChatTweaker\\UnityTemp",
      ),
    );
  },
};

export const BrokenJunction: Story = {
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

export const OtherLink: Story = {
  decorators: [
    withUnityTempJunctionWails({
      ...UNITY_TEMP_NORMAL_AVAILABLE,
      kind: "other",
      targetPath: "D:\\elsewhere",
    }),
  ],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-other-reason"),
    ).toBeVisible();
    await expect(canvas.queryByTestId("unity-temp-create-btn")).toBeNull();
    await expect(canvas.queryByTestId("unity-temp-remove-btn")).toBeNull();
    await expect(canvas.getByTestId("unity-temp-recheck-btn")).toBeEnabled();
  },
};

export const VRChatRunning: Story = {
  decorators: [
    withUnityTempJunctionWails({
      ...UNITY_TEMP_NORMAL_AVAILABLE,
      vrchatRunning: true,
    }),
  ],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByTestId("unity-temp-vrchat-running"),
    ).toBeVisible();
    await expect(canvas.getByTestId("unity-temp-create-btn")).toBeDisabled();
    await expect(canvas.getByTestId("unity-temp-recheck-btn")).toBeEnabled();
  },
};
