import { describe, it, expect } from "vitest";
import type { LaunchArgsParsedDTO } from "../wails/app";
import { PRIORITY_OMIT } from "../wails/app";
import {
  IK_CALIBRATION_RANGE_DEFAULT,
  IK_CUSTOM_ARM_RATIO_DEFAULT,
  defaultValueOptionsEnabled,
} from "./launcherProfileEdits";
import { defaultLaunchArgs, sanitizeLaunchArgs } from "./launcherLaunchArgs";

function args(overrides: Partial<LaunchArgsParsedDTO> = {}) {
  return { ...defaultLaunchArgs(), ...overrides };
}

describe("launcherLaunchArgs", () => {
  describe("defaultLaunchArgs", () => {
    it("returns the GUI default state with value options omitted", () => {
      expect(defaultLaunchArgs()).toEqual({
        ...defaultLaunchArgs(),
        noVr: false,
        screenMode: "",
        screenWidth: 0,
        screenHeight: 0,
        fps: 90,
        skipRegistry: false,
        processPriority: PRIORITY_OMIT,
        mainThreadPriority: PRIORITY_OMIT,
        monitor: 0,
        profile: -1,
        midi: "",
        ignoreTrackers: "",
        osc: "",
        affinity: "",
        customArmRatio: 0,
        calibrationRange: 0,
        custom: "",
      });
    });

    it("returns a fresh object on every call", () => {
      expect(defaultLaunchArgs()).not.toBe(defaultLaunchArgs());
    });
  });

  describe("sanitizeLaunchArgs", () => {
    it("keeps values of enabled options", () => {
      const out = sanitizeLaunchArgs(
        args({
          screenWidth: 1920,
          screenHeight: 1080,
          monitor: 2,
          fps: 144,
          processPriority: -2,
          mainThreadPriority: 1,
          profile: 3,
          midi: "device1",
          ignoreTrackers: "serial1",
          osc: "9000",
          affinity: "FFFF",
          customArmRatio: 0.5,
          calibrationRange: 0.7,
        }),
        {
          ...defaultValueOptionsEnabled(),
          resolution: true,
          monitor: true,
          fps: true,
          processPriority: true,
          mainThreadPriority: true,
          profile: true,
          midi: true,
          ignoreTrackers: true,
          osc: true,
          affinity: true,
          customArmRatio: true,
          calibrationRange: true,
        },
      );
      expect(out).toEqual(
        expect.objectContaining({
          screenWidth: 1920,
          screenHeight: 1080,
          monitor: 2,
          fps: 144,
          processPriority: -2,
          mainThreadPriority: 1,
          profile: 3,
          midi: "device1",
          ignoreTrackers: "serial1",
          osc: "9000",
          affinity: "FFFF",
          customArmRatio: 0.5,
          calibrationRange: 0.7,
        }),
      );
    });

    it("drops values of disabled options", () => {
      const out = sanitizeLaunchArgs(
        args({
          screenWidth: 1920,
          screenHeight: 1080,
          monitor: 2,
          fps: 144,
          processPriority: 1,
          mainThreadPriority: 1,
          profile: 0,
          midi: "device1",
          ignoreTrackers: "serial1",
          osc: "9000",
          affinity: "FFFF",
          customArmRatio: 0.5,
          calibrationRange: 0.7,
        }),
        defaultValueOptionsEnabled(),
      );
      expect(out).toEqual(
        expect.objectContaining({
          screenWidth: 0,
          screenHeight: 0,
          monitor: 0,
          fps: 0,
          processPriority: PRIORITY_OMIT,
          mainThreadPriority: PRIORITY_OMIT,
          profile: -1,
          midi: "",
          ignoreTrackers: "",
          osc: "",
          affinity: "",
          customArmRatio: 0,
          calibrationRange: 0,
        }),
      );
    });

    it("omits priorities outside the -2..2 integer range", () => {
      const enabled = {
        ...defaultValueOptionsEnabled(),
        processPriority: true,
        mainThreadPriority: true,
      };
      expect(
        sanitizeLaunchArgs(args({ processPriority: 3 }), enabled)
          .processPriority,
      ).toBe(PRIORITY_OMIT);
      expect(
        sanitizeLaunchArgs(args({ processPriority: -3 }), enabled)
          .processPriority,
      ).toBe(PRIORITY_OMIT);
      expect(
        sanitizeLaunchArgs(args({ mainThreadPriority: 1.5 }), enabled)
          .mainThreadPriority,
      ).toBe(PRIORITY_OMIT);
    });

    it("normalizes non-negative integer fields", () => {
      const enabled = {
        ...defaultValueOptionsEnabled(),
        monitor: true,
        profile: true,
      };
      const out = sanitizeLaunchArgs(
        args({ monitor: 2.9, profile: 1.5 }),
        enabled,
      );
      expect(out.monitor).toBe(2);
      expect(out.profile).toBe(-1);
      expect(sanitizeLaunchArgs(args({ monitor: -1 }), enabled).monitor).toBe(
        0,
      );
      expect(
        sanitizeLaunchArgs(args({ screenWidth: -5, fps: -1 }), enabled)
          .screenWidth,
      ).toBe(0);
      expect(sanitizeLaunchArgs(args({ fps: -1 }), enabled).fps).toBe(0);
    });

    it("restores the IK defaults when an enabled IK value is not positive", () => {
      const enabled = {
        ...defaultValueOptionsEnabled(),
        customArmRatio: true,
        calibrationRange: true,
      };
      expect(
        sanitizeLaunchArgs(args({ customArmRatio: 0 }), enabled).customArmRatio,
      ).toBe(IK_CUSTOM_ARM_RATIO_DEFAULT);
      expect(
        sanitizeLaunchArgs(args({ customArmRatio: -1 }), enabled)
          .customArmRatio,
      ).toBe(IK_CUSTOM_ARM_RATIO_DEFAULT);
      expect(
        sanitizeLaunchArgs(args({ calibrationRange: Number.NaN }), enabled)
          .calibrationRange,
      ).toBe(IK_CALIBRATION_RANGE_DEFAULT);
    });

    it("coerces IK tracking flags to booleans", () => {
      const out = sanitizeLaunchArgs(
        args({
          disableShoulderTracking: "yes" as unknown as boolean,
          enableIkDebugLogging: 1 as unknown as boolean,
          freezeTrackingOnDisconnect: undefined as unknown as boolean,
        }),
        defaultValueOptionsEnabled(),
      );
      expect(out.disableShoulderTracking).toBe(true);
      expect(out.enableIkDebugLogging).toBe(true);
      expect(out.freezeTrackingOnDisconnect).toBe(false);
    });

    it("does not mutate the input", () => {
      const input = args({ monitor: 2.9 });
      sanitizeLaunchArgs(input, defaultValueOptionsEnabled());
      expect(input.monitor).toBe(2.9);
    });
  });
});
