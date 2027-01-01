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

function makeAnimationResult(over: boolean) {
  return {
    outputPath: "C:/Pictures/VRChat/vrctweaker-exports/animation.gif",
    width: over ? 1080 : 720,
    height: over ? 608 : 405,
    byteSize: over ? 18_000_000 : 1_200_000,
    frameCount: 2,
    exceedsXLimit: over,
    screenshot: {
      id: "gif-1",
      filePath: "C:/Pictures/VRChat/vrctweaker-exports/animation.gif",
      worldId: "",
      worldName: "",
    },
  };
}

function animationDialogMocks(over: boolean) {
  return {
    ScreenshotExportPreviewDataURL: () => Promise.resolve(preview),
    ScreenshotThumbnailDataURL: () => Promise.resolve(preview),
    CancelGalleryAnimationEstimate: () => Promise.resolve(),
    EstimateGalleryAnimation: () => Promise.resolve(makeAnimationResult(over)),
    CreateGalleryAnimation: () => Promise.resolve(makeAnimationResult(over)),
  };
}

const meta: Meta<typeof GalleryAnimationDialog> = {
  title: "Gallery/GalleryAnimationDialog",
  component: GalleryAnimationDialog,
  decorators: [withWailsApp(animationDialogMocks(false))],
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
  decorators: [withWailsApp(animationDialogMocks(true))],
  render: () => ({
    components: { GalleryAnimationDialog },
    setup() {
      const open = ref(true);
      return { open, frames };
    },
    template: '<GalleryAnimationDialog v-model="open" :screenshots="frames" />',
  }),
};
