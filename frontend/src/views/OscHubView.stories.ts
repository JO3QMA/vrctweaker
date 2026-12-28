import type { Decorator, Meta, StoryObj } from "@storybook/vue3-vite";
import OscHubView from "./OscHubView.vue";
import { withWailsApp } from "../stories/wailsDecorator";
import { createOscHubHostMockHelpers } from "../../e2e/fixtures/osc-hub-host-mock";

const oscHubHostHelpers = createOscHubHostMockHelpers();

const baseSettings = () =>
  Promise.resolve({
    listenHost: "127.0.0.1",
    listenPort: 9001,
    autoStart: false,
    targets: [
      {
        id: "t1",
        name: "Companion",
        host: "127.0.0.1",
        port: 9002,
        enabled: true,
      },
    ],
  });

function withOscHubWails(
  status: () => Promise<Record<string, unknown>>,
  extra: Record<string, (...args: never[]) => unknown> = {},
): Decorator {
  return withWailsApp({
    GetOscHubSettings: baseSettings,
    GetOscHubStatus: status,
    SetOscHubSettings: () => Promise.resolve(),
    StartOscHub: () => Promise.resolve(),
    StopOscHub: () => Promise.resolve(),
    OpenExternalURL: () => Promise.resolve(),
    OscHubHostIsValid: (host: string) =>
      Promise.resolve(oscHubHostHelpers.oscHubHostIsValid(host)),
    OscHubHostIsLoopback: (host: string) =>
      Promise.resolve(oscHubHostHelpers.oscHubHostIsLoopback(host)),
    ...extra,
  });
}

const meta: Meta<typeof OscHubView> = {
  title: "Views/OscHubView",
  component: OscHubView,
};

export default meta;
type Story = StoryObj<typeof OscHubView>;

export const Idle: Story = {
  decorators: [
    withOscHubWails(() =>
      Promise.resolve({
        running: false,
        listenHost: "127.0.0.1",
        listenPort: 9001,
        listenAddress: "127.0.0.1:9001",
        packetsReceived: 0,
        packetsForwarded: 0,
        targets: [],
      }),
    ),
  ],
};

export const Running: Story = {
  decorators: [
    withOscHubWails(() =>
      Promise.resolve({
        running: true,
        listenHost: "127.0.0.1",
        listenPort: 9001,
        listenAddress: "127.0.0.1:9001",
        packetsReceived: 120,
        packetsForwarded: 240,
        targets: [
          {
            id: "t1",
            name: "Companion",
            host: "127.0.0.1",
            port: 9002,
            enabled: true,
            lastError: "",
            forwardFails: 0,
          },
        ],
      }),
    ),
  ],
};

export const TargetForwardError: Story = {
  decorators: [
    withOscHubWails(() =>
      Promise.resolve({
        running: true,
        listenHost: "127.0.0.1",
        listenPort: 9001,
        listenAddress: "127.0.0.1:9001",
        packetsReceived: 8,
        packetsForwarded: 4,
        targets: [
          {
            id: "t1",
            name: "Companion",
            host: "127.0.0.1",
            port: 9002,
            enabled: true,
            lastError: "oscHubPortInUse",
            forwardFails: 2,
          },
        ],
      }),
    ),
  ],
};

export const StoredNonLoopbackListenHost: Story = {
  decorators: [
    withOscHubWails(
      () =>
        Promise.resolve({
          running: false,
          listenHost: "0.0.0.0",
          listenPort: 9001,
          listenAddress: "0.0.0.0:9001",
          packetsReceived: 0,
          packetsForwarded: 0,
          targets: [],
        }),
      {
        GetOscHubSettings: () =>
          Promise.resolve({
            listenHost: "0.0.0.0",
            listenPort: 9001,
            autoStart: false,
            targets: [],
          }),
      },
    ),
  ],
};

export const PortInUseError: Story = {
  decorators: [
    withOscHubWails(
      () =>
        Promise.resolve({
          running: false,
          listenHost: "127.0.0.1",
          listenPort: 9001,
          listenAddress: "127.0.0.1:9001",
          packetsReceived: 0,
          packetsForwarded: 0,
          targets: [],
        }),
      {
        StartOscHub: () => Promise.reject(new Error("oscHubPortInUse")),
      },
    ),
  ],
};
