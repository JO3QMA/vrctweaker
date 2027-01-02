import type { Meta, StoryObj } from "@storybook/vue3-vite";
import GalleryView from "./GalleryView.vue";
import { withWailsApp } from "../stories/wailsDecorator";

const galleryWailsBase = {
  Screenshots: () => Promise.resolve([]),
  SearchScreenshots: () => Promise.resolve([]),
  ScreenshotPlaybackDataURL: () => Promise.resolve(""),
  CancelGalleryAnimationEstimate: () => Promise.resolve(),
  EstimateGalleryAnimation: () =>
    Promise.resolve({
      width: 720,
      height: 405,
      byteSize: 800_000,
      frameCount: 2,
      exceedsXLimit: false,
    }),
  CreateGalleryAnimation: () =>
    Promise.resolve({
      width: 720,
      height: 405,
      byteSize: 800_000,
      frameCount: 2,
      exceedsXLimit: false,
    }),
  IsGalleryScanning: () => Promise.resolve(false),
  GetVRChatConfig: () =>
    Promise.resolve({
      cameraResWidth: 1920,
      cameraResHeight: 1080,
      screenshotResWidth: 1920,
      screenshotResHeight: 1080,
      pictureOutputFolder: "C:/Pictures/VRChat",
      pictureOutputSplitByDate: true,
      fpvSteadycamFov: 90,
      cacheDirectory: "",
      cacheSize: 0,
      cacheExpiryDelay: 0,
    }),
  DefaultVRChatPictureFolder: () => Promise.resolve("C:/Pictures/VRChat"),
};

const meta = {
  title: "Views/GalleryView",
  component: GalleryView,
  tags: ["autodocs"],
  parameters: {
    layout: "fullscreen",
    docs: {
      description: {
        component:
          "Flat thumbnail grid with sticky day section headers. Year dividers appear when the calendar year changes; day labels omit the year (e.g. 9月4日). Filter toolbar: criteria group (world search + date range) and actions group (refresh + scan folder), height-aligned at default control size.",
      },
    },
  },
} satisfies Meta<typeof GalleryView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const Empty: Story = {
  decorators: [withWailsApp(galleryWailsBase)],
};

export const Loading: Story = {
  decorators: [
    withWailsApp({
      ...galleryWailsBase,
      Screenshots: () => new Promise(() => {}),
    }),
  ],
};

const storyThumb =
  "data:image/svg+xml," +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><rect fill="#3d5470" width="100%" height="100%"/></svg>',
  );

const storyShots = [
  {
    id: "story-1",
    filePath: "C:/Pictures/VRChat/shot1.png",
    worldId: "wrld_demo",
    worldName: "Story World",
    takenAt: "2024-06-01T12:00:00Z",
    fileSizeBytes: 2_000_000,
  },
  {
    id: "story-2",
    filePath: "C:/Pictures/VRChat/shot2.png",
    worldId: "wrld_demo",
    worldName: "Story World",
    takenAt: "2024-06-01T12:03:00Z",
    fileSizeBytes: 2_100_000,
  },
  {
    id: "story-gif",
    filePath: "C:/Pictures/VRChat/vrctweaker-exports/animation.gif",
    worldId: "wrld_demo",
    worldName: "Story World",
    takenAt: "2024-06-01T12:10:00Z",
    fileSizeBytes: 900_000,
  },
];

export const MultiSelectWithGif: Story = {
  decorators: [
    withWailsApp({
      ...galleryWailsBase,
      Screenshots: () => Promise.resolve(storyShots),
      SearchScreenshots: () => Promise.resolve(storyShots),
      ScreenshotThumbnailDataURL: () => Promise.resolve(storyThumb),
      ScreenshotPlaybackDataURL: () => Promise.resolve(storyThumb),
      ScreenshotExportPreviewDataURL: () => Promise.resolve(storyThumb),
    }),
  ],
};
