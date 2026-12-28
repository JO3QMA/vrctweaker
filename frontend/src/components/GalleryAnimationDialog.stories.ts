import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import GalleryAnimationDialog from "./GalleryAnimationDialog.vue";
import { withWailsApp } from "../stories/wailsDecorator";
import type { ScreenshotDTO } from "../wails/app";

const frames: ScreenshotDTO[] = [
  {
    id: "story-a",
    filePath: "C:/Pictures/VRChat/a.png",
    worldId: "wrld_demo",
    worldName: "Story World",
    takenAt: "2024-06-01T12:00:00Z",
    fileSizeBytes: 2_000_000,
  },
  {
    id: "story-b",
    filePath: "C:/Pictures/VRChat/b.png",
    worldId: "wrld_demo",
    worldName: "Story World",
    takenAt: "2024-06-01T12:00:02Z",
    fileSizeBytes: 2_100_000,
  },
];

const preview =
  "data:image/svg+xml," +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><rect fill="#444" width="100%" height="100%"/></svg>',
  );

const meta: Meta<typeof GalleryAnimationDialog> = {
  title: "Gallery/GalleryAnimationDialog",
  component: GalleryAnimationDialog,
  decorators: [
    withWailsApp({
      ScreenshotExportPreviewDataURL: () => Promise.resolve(preview),
      ScreenshotThumbnailDataURL: () => Promise.resolve(preview),
      CancelGalleryAnimationEstimate: () => Promise.resolve(),
      EstimateGalleryAnimation: () =>
        Promise.resolve({
          width: 720,
          height: 405,
          byteSize: 1_200_000,
          frameCount: 2,
          exceedsXLimit: false,
        }),
      CreateGalleryAnimation: () =>
        Promise.resolve({
          outputPath: "C:/Pictures/VRChat/vrctweaker-exports/animation.gif",
          width: 720,
          height: 405,
          byteSize: 1_200_000,
          frameCount: 2,
          exceedsXLimit: false,
          screenshot: {
            id: "gif-1",
            filePath: "C:/Pictures/VRChat/vrctweaker-exports/animation.gif",
            worldId: "",
            worldName: "",
          },
        }),
    }),
  ],
};

export default meta;
type Story = StoryObj<typeof GalleryAnimationDialog>;

export const Open: Story = {
  render: () => ({
    components: { GalleryAnimationDialog },
    setup() {
      const open = ref(true);
      return { open, frames };
    },
    template: '<GalleryAnimationDialog v-model="open" :screenshots="frames" />',
  }),
};

export const OverXLimit: Story = {
  decorators: [
    withWailsApp({
      ScreenshotExportPreviewDataURL: () => Promise.resolve(preview),
      ScreenshotThumbnailDataURL: () => Promise.resolve(preview),
      CancelGalleryAnimationEstimate: () => Promise.resolve(),
      EstimateGalleryAnimation: () =>
        Promise.resolve({
          width: 1080,
          height: 608,
          byteSize: 18_000_000,
          frameCount: 2,
          exceedsXLimit: true,
        }),
      CreateGalleryAnimation: () =>
        Promise.resolve({
          width: 1080,
          height: 608,
          byteSize: 18_000_000,
          frameCount: 2,
          exceedsXLimit: true,
        }),
    }),
  ],
  render: () => ({
    components: { GalleryAnimationDialog },
    setup() {
      const open = ref(true);
      return { open, frames };
    },
    template: '<GalleryAnimationDialog v-model="open" :screenshots="frames" />',
  }),
};
