import type { Meta, StoryObj } from "@storybook/vue3-vite";
import WorldDetailView from "./WorldDetailView.vue";
import { withRouter, withWailsApp } from "../stories/wailsDecorator";

const sampleDetail = {
  worldId: "wrld_story_detail",
  displayName: "Storybook World",
  description: "ワールド説明のサンプルです。",
  tags: ["story", "test"],
  thumbnailUrl:
    "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
  lastVisitedAt: "2025-06-01T10:00:00Z",
  metadataStatus: "ok",
  visits: [
    {
      playSessionId: "ps_1",
      startedAt: "2025-06-01T09:00:00Z",
      endedAt: "2025-06-01T10:30:00Z",
      durationSec: 5400,
      instanceId: "wrld_story_detail:88577~region(jp)",
    },
  ],
};

const meta = {
  title: "Views/WorldDetailView",
  component: WorldDetailView,
  tags: ["autodocs"],
  parameters: { layout: "fullscreen" },
} satisfies Meta<typeof WorldDetailView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithData: Story = {
  decorators: [
    withRouter({
      name: "world-detail",
      params: { worldId: "wrld_story_detail" },
    }),
    withWailsApp({
      GetWorldDetail: () => Promise.resolve(sampleDetail),
      EncountersByWorldID: () => Promise.resolve([]),
    }),
  ],
};

export const MetadataUnavailable: Story = {
  decorators: [
    withRouter({
      name: "world-detail",
      params: { worldId: "wrld_offline" },
    }),
    withWailsApp({
      GetWorldDetail: () =>
        Promise.resolve({
          ...sampleDetail,
          worldId: "wrld_offline",
          description: "",
          tags: [],
          metadataStatus: "unavailable",
          visits: [],
        }),
      EncountersByWorldID: () => Promise.resolve([]),
    }),
  ],
};

export const EmptyVisits: Story = {
  decorators: [
    withRouter({
      name: "world-detail",
      params: { worldId: "wrld_empty_visits" },
    }),
    withWailsApp({
      GetWorldDetail: () =>
        Promise.resolve({
          ...sampleDetail,
          worldId: "wrld_empty_visits",
          visits: [],
        }),
      EncountersByWorldID: () => Promise.resolve([]),
    }),
  ],
};
