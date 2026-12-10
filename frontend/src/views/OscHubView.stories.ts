import type { Decorator, Meta, StoryObj } from "@storybook/vue3-vite";
import OscHubView from "./OscHubView.vue";
import { withWailsApp } from "../stories/wailsDecorator";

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

function oscHubHostIsValidStub(host: string): boolean {
  const h = host.trim();
  if (!h || h === "example.com") return false;
  return h === "localhost" || h.includes(".") || h.includes(":");
}

function oscHubHostIsLoopbackStub(host: string): boolean {
  const h = host.trim().toLowerCase();
  return (
    h === "localhost" ||
    h.startsWith("127.") ||
    h === "::1" ||
    h === "0:0:0:0:0:0:0:1" ||
    h === "::ffff:127.0.0.1"
  );
}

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
      Promise.resolve(oscHubHostIsValidStub(host)),
    OscHubHostIsLoopback: (host: string) =>
      Promise.resolve(oscHubHostIsLoopbackStub(host)),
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

export const RunningOnLan: Story = {
  decorators: [
    withOscHubWails(() =>
      Promise.resolve({
        running: true,
        listenHost: "0.0.0.0",
        listenPort: 9001,
        listenAddress: "0.0.0.0:9001",
        packetsReceived: 3,
        packetsForwarded: 3,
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

export const LanBindWarning: Story = {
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
