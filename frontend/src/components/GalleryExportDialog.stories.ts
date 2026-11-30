import type { Meta, StoryObj } from "@storybook/vue3-vite";
import GalleryExportDialog from "./GalleryExportDialog.vue";
import { ref } from "vue";
import { withWailsApp } from "../stories/wailsDecorator";
import type { ScreenshotDTO } from "../wails/app";

const sample: ScreenshotDTO = {
  id: "story-shot",
  filePath: "C:/Pictures/VRChat/sample.png",
  worldId: "wrld_demo",
  worldName: "Story World",
  takenAt: "2024-06-01T12:00:00Z",
  fileSizeBytes: 2_000_000,
};

const baseEstimate = {
  width: 1920,
  height: 1080,
  byteSize: 800_000,
  jpegQuality: 85,
  unadjustedByteSize: 800_000,
  autoReducedQuality: false,
  autoReducedLongEdge: false,
};

const meta: Meta<typeof GalleryExportDialog> = {
  title: "Gallery/GalleryExportDialog",
  component: GalleryExportDialog,
  decorators: [
    withWailsApp({
      GetScreenshotImageDimensions: () =>
        Promise.resolve({ width: 1920, height: 1080 }),
      EstimateScreenshotExport: () => Promise.resolve({ ...baseEstimate }),
      ScreenshotThumbnailDataURL: () =>
        Promise.resolve(
          "data:image/svg+xml," +
            encodeURIComponent(
              '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><rect fill="#444" width="100%" height="100%"/></svg>',
            ),
        ),
      ScreenshotExportPreviewDataURL: () =>
        Promise.resolve(
          "data:image/svg+xml," +
            encodeURIComponent(
              '<svg xmlns="http://www.w3.org/2000/svg" width="1920" height="1080"><rect fill="#444" width="100%" height="100%"/></svg>',
            ),
        ),
      ExportScreenshotForSharing: () =>
        Promise.resolve({
          outputPath: "C:/Pictures/VRChat/vrctweaker-exports/sample_export.jpg",
          ...baseEstimate,
        }),
      RevealExportedFile: () => Promise.resolve(),
    }),
  ],
};

export default meta;
type Story = StoryObj<typeof GalleryExportDialog>;

export const Open: Story = {
  render: () => ({
    components: { GalleryExportDialog },
    setup() {
      const open = ref(true);
      return { open, sample };
    },
    template: '<GalleryExportDialog v-model="open" :screenshot="sample" />',
  }),
};

export const XAutoReductionBanner: Story = {
  decorators: [
    withWailsApp({
      GetScreenshotImageDimensions: () =>
        Promise.resolve({ width: 3840, height: 2160 }),
      EstimateScreenshotExport: () =>
        Promise.resolve({
          width: 1920,
          height: 1080,
          byteSize: 4_800_000,
          jpegQuality: 72,
          unadjustedByteSize: 8_200_000,
          autoReducedQuality: true,
          autoReducedLongEdge: true,
        }),
      ScreenshotThumbnailDataURL: () =>
        Promise.resolve(
          "data:image/svg+xml," +
            encodeURIComponent(
              '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><rect fill="#444" width="100%" height="100%"/></svg>',
            ),
        ),
      ScreenshotExportPreviewDataURL: () =>
        Promise.resolve(
          "data:image/svg+xml," +
            encodeURIComponent(
              '<svg xmlns="http://www.w3.org/2000/svg" width="3840" height="2160"><rect fill="#444" width="100%" height="100%"/></svg>',
            ),
        ),
      ExportScreenshotForSharing: () =>
        Promise.resolve({
          outputPath: "C:/Pictures/VRChat/vrctweaker-exports/sample_export.jpg",
          width: 1920,
          height: 1080,
          byteSize: 4_800_000,
          jpegQuality: 72,
          unadjustedByteSize: 8_200_000,
          autoReducedQuality: true,
          autoReducedLongEdge: true,
        }),
      RevealExportedFile: () => Promise.resolve(),
    }),
  ],
  render: () => ({
    components: { GalleryExportDialog },
    setup() {
      const open = ref(true);
      return { open, sample };
    },
    template: '<GalleryExportDialog v-model="open" :screenshot="sample" />',
  }),
};
