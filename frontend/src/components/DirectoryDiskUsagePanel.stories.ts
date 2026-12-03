import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import DirectoryDiskUsagePanel from "./DirectoryDiskUsagePanel.vue";
import { App } from "../wails/app";

const meta = {
  title: "Components/DirectoryDiskUsagePanel",
  component: DirectoryDiskUsagePanel,
  tags: ["autodocs"],
  parameters: {
    layout: "padded",
  },
  decorators: [
    () => {
      const original = App.getVRChatConfigDiskUsage;
      return {
        setup() {
          return {};
        },
        mounted() {
          void original;
        },
        unmounted() {
          void original;
        },
        template: "<story />",
      };
    },
  ],
} satisfies Meta<typeof DirectoryDiskUsagePanel>;

export default meta;
type Story = StoryObj<typeof meta>;

function mockUsage(
  overrides: Partial<{
    directoryBytes: number;
    limitBytes?: number;
    volumeTotalBytes: number;
    volumeFreeBytes: number;
  }>,
) {
  App.getVRChatConfigDiskUsage = async (kind: string) => ({
    resolvedPath:
      kind === "cache"
        ? "/home/user/VRChat/Cache"
        : "/home/user/Pictures/VRChat",
    directoryBytes: 12_400_000_000,
    limitBytes: kind === "cache" ? 30_000_000_000 : undefined,
    volumeTotalBytes: 500_000_000_000,
    volumeFreeBytes: 142_000_000_000,
    ...overrides,
    ...(kind === "cache" && overrides.limitBytes !== undefined
      ? { limitBytes: overrides.limitBytes }
      : {}),
  });
}

export const CacheNormal: Story = {
  args: { kind: "cache" },
  loaders: [() => mockUsage({})],
};

export const PictureNormal: Story = {
  args: { kind: "picture" },
  loaders: [() => mockUsage({})],
};

export const DriveWarning: Story = {
  args: { kind: "cache" },
  loaders: [
    () =>
      mockUsage({
        volumeTotalBytes: 100_000_000_000,
        volumeFreeBytes: 8_000_000_000,
      }),
  ],
};

export const DriveDanger: Story = {
  args: { kind: "cache" },
  loaders: [
    () =>
      mockUsage({
        volumeTotalBytes: 100_000_000_000,
        volumeFreeBytes: 4_000_000_000,
      }),
  ],
};

export const CacheAtLimit: Story = {
  args: { kind: "cache" },
  loaders: [
    () =>
      mockUsage({
        directoryBytes: 30_000_000_000,
        limitBytes: 30_000_000_000,
      }),
  ],
};

export const ErrorState: Story = {
  args: { kind: "cache" },
  loaders: [
    () => {
      App.getVRChatConfigDiskUsage = async () => {
        throw new Error("disk usage path does not exist");
      };
    },
  ],
};

export const LoadingState: Story = {
  args: { kind: "cache" },
  render: (args) => ({
    components: { DirectoryDiskUsagePanel },
    setup() {
      const gate = ref(true);
      App.getVRChatConfigDiskUsage = () =>
        new Promise((resolve) => {
          setTimeout(
            () =>
              resolve({
                resolvedPath: "/tmp",
                directoryBytes: 1,
                limitBytes: 30_000_000_000,
                volumeTotalBytes: 100,
                volumeFreeBytes: 50,
              }),
            gate.value ? 60_000 : 0,
          );
        });
      return { args };
    },
    template: '<DirectoryDiskUsagePanel v-bind="args" />',
  }),
};
