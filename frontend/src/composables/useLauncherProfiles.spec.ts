import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { defineComponent, ref } from "vue";
import {
  ElMessageBox,
  type FormInstance,
  type MessageBoxData,
} from "element-plus";
import type { LaunchArgsParsedDTO, LaunchProfileDTO } from "../wails/app";
import { showToast } from "../utils/showToast";
import { useLauncherProfiles } from "./useLauncherProfiles";

const {
  mockLaunchProfiles,
  mockParseLaunchArgsForGUI,
  mockMergeLaunchArgsForGUI,
  mockSaveLaunchProfile,
  mockDeleteLaunchProfile,
  mockLaunchVRChatWithArgs,
} = vi.hoisted(() => ({
  mockLaunchProfiles: vi.fn(),
  mockParseLaunchArgsForGUI: vi.fn(),
  mockMergeLaunchArgsForGUI: vi.fn(),
  mockSaveLaunchProfile: vi.fn(),
  mockDeleteLaunchProfile: vi.fn(),
  mockLaunchVRChatWithArgs: vi.fn(),
}));

vi.mock("../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      launchProfiles: mockLaunchProfiles,
      parseLaunchArgsForGUI: mockParseLaunchArgsForGUI,
      mergeLaunchArgsForGUI: mockMergeLaunchArgsForGUI,
      saveLaunchProfile: mockSaveLaunchProfile,
      deleteLaunchProfile: mockDeleteLaunchProfile,
      launchVRChatWithArgs: mockLaunchVRChatWithArgs,
      getLogicalProcessorCount: vi.fn().mockResolvedValue(16),
      validateLaunchJoinFields: vi.fn().mockResolvedValue(undefined),
    },
  };
});

const sampleProfiles: LaunchProfileDTO[] = [
  {
    id: "1",
    name: "Default",
    arguments: "-screen-fullscreen 1",
    isDefault: true,
  },
  {
    id: "2",
    name: "Second",
    arguments: "",
    isDefault: false,
  },
];

function parsedArgs(overrides: Partial<LaunchArgsParsedDTO> = {}) {
  return {
    noVr: false,
    screenMode: "",
    screenWidth: 0,
    screenHeight: 0,
    fps: 0,
    skipRegistry: false,
    processPriority: -999,
    mainThreadPriority: -999,
    monitor: 0,
    profile: -1,
    enableDebugGui: false,
    enableSDKLogLevels: false,
    enableUdonDebugLogging: false,
    midi: "",
    watchWorlds: false,
    watchAvatars: false,
    ignoreTrackers: "",
    videoDecoding: "" as const,
    disableAMDStutterWorkaround: false,
    osc: "",
    affinity: "",
    enforceWorldServerChecks: false,
    customArmRatio: 0,
    disableShoulderTracking: false,
    enableIkDebugLogging: false,
    calibrationRange: 0,
    freezeTrackingOnDisconnect: false,
    custom: "",
    ...overrides,
  };
}

/** ElMessageBox.confirm が「確認」で解決するときの値。 */
const confirmChoice = "confirm" as unknown as MessageBoxData;

function mountProfiles() {
  const formRef = ref<FormInstance>({
    validate: () => Promise.resolve(true),
  } as unknown as FormInstance);
  let launcher!: ReturnType<typeof useLauncherProfiles>;
  const wrapper = mount(
    defineComponent({
      setup() {
        launcher = useLauncherProfiles({ formRef });
        return () => null;
      },
    }),
  );
  return { ...launcher, formRef, wrapper };
}

describe("useLauncherProfiles", () => {
  let errorSpy: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    vi.clearAllMocks();
    errorSpy = vi.spyOn(showToast, "error").mockImplementation(() => ({
      close: vi.fn(),
    }));
    mockLaunchProfiles.mockResolvedValue([...sampleProfiles]);
    mockParseLaunchArgsForGUI.mockImplementation(async () => parsedArgs());
    mockMergeLaunchArgsForGUI.mockResolvedValue("");
    mockSaveLaunchProfile.mockResolvedValue(undefined);
    mockDeleteLaunchProfile.mockResolvedValue(undefined);
    mockLaunchVRChatWithArgs.mockResolvedValue(undefined);
  });

  it("loads profiles on mount and opens the default one without unsaved edits", async () => {
    const lp = mountProfiles();
    await flushPromises();

    expect(lp.profiles.value).toEqual(sampleProfiles);
    expect(lp.selected.value?.id).toBe("1");
    expect(lp.form.model.name).toBe("Default");
    expect(lp.isDirty.value).toBe(false);
    lp.wrapper.unmount();
  });

  it("tracks unsaved edits until a save completes", async () => {
    const lp = mountProfiles();
    await flushPromises();

    lp.form.model.name = "  Renamed  ";
    expect(lp.isDirty.value).toBe(true);

    // 保存後は一覧から取得し直した行（保存済みの名前）を選択し直す
    mockLaunchProfiles.mockResolvedValue([
      { ...sampleProfiles[0]!, name: "Renamed" },
      sampleProfiles[1]!,
    ]);
    mockMergeLaunchArgsForGUI.mockResolvedValue("-screen-fullscreen 1");
    expect(await lp.save()).toBe(true);

    expect(mockMergeLaunchArgsForGUI).toHaveBeenCalledTimes(1);
    expect(mockSaveLaunchProfile).toHaveBeenCalledWith(
      expect.objectContaining({ id: "1", name: "Renamed" }),
    );
    expect(lp.selected.value?.name).toBe("Renamed");
    expect(lp.form.model.name).toBe("Renamed");
    expect(lp.isDirty.value).toBe(false);
    expect(errorSpy).not.toHaveBeenCalled();
    lp.wrapper.unmount();
  });

  it("returns false and keeps the edits when the saved profile is missing from the refreshed list", async () => {
    const lp = mountProfiles();
    await flushPromises();
    lp.form.model.name = "Renamed";

    mockLaunchProfiles.mockResolvedValue([]);
    expect(await lp.save()).toBe(false);

    expect(mockSaveLaunchProfile).toHaveBeenCalledTimes(1);
    expect(errorSpy).toHaveBeenCalledWith(
      "保存したプロファイルが一覧に見つかりません",
    );
    expect(lp.isDirty.value).toBe(true);
    lp.wrapper.unmount();
  });

  it("shows an error toast and keeps the edits when saving fails", async () => {
    const lp = mountProfiles();
    await flushPromises();
    lp.form.model.name = "Renamed";
    mockSaveLaunchProfile.mockRejectedValue(new Error("db locked"));

    expect(await lp.save()).toBe(false);

    expect(errorSpy).toHaveBeenCalledWith("db locked");
    expect(lp.selected.value?.name).toBe("Renamed");
    expect(lp.isDirty.value).toBe(true);
    lp.wrapper.unmount();
  });

  it("ignores a save that completes after the view is unmounted", async () => {
    let releaseSave!: () => void;
    mockSaveLaunchProfile.mockImplementation(
      () =>
        new Promise<void>((resolve) => {
          releaseSave = resolve;
        }),
    );
    const lp = mountProfiles();
    await flushPromises();
    lp.form.model.name = "Renamed";

    const saving = lp.save();
    await flushPromises();
    lp.wrapper.unmount();
    releaseSave();
    await flushPromises();

    expect(await saving).toBe(false);
    expect(mockLaunchProfiles).toHaveBeenCalledTimes(1);
  });

  it("launches with the edited state without saving", async () => {
    const lp = mountProfiles();
    await flushPromises();
    lp.launchArgs.value.noVr = true;
    mockMergeLaunchArgsForGUI.mockResolvedValue("-no-vr");

    await lp.launch();

    expect(mockMergeLaunchArgsForGUI).toHaveBeenCalledWith(
      expect.objectContaining({ noVr: true }),
    );
    expect(mockLaunchVRChatWithArgs).toHaveBeenCalledWith("-no-vr", "1");
    expect(mockSaveLaunchProfile).not.toHaveBeenCalled();
    expect(lp.isDirty.value).toBe(true);
    lp.wrapper.unmount();
  });

  it("creates a profile and opens it, falling back to the default when it cannot be resolved", async () => {
    mockLaunchProfiles
      .mockResolvedValueOnce([...sampleProfiles])
      .mockResolvedValueOnce([...sampleProfiles]);
    const lp = mountProfiles();
    await flushPromises();

    await lp.requestAddNew();

    expect(mockSaveLaunchProfile).toHaveBeenCalledWith({
      id: "",
      name: "新しいプロファイル",
      arguments: "",
      isDefault: false,
    });
    expect(lp.selected.value?.id).toBe("1");
    expect(lp.isDirty.value).toBe(false);
    lp.wrapper.unmount();
  });

  it("restores the previous profile when creating fails", async () => {
    mockLaunchProfiles
      .mockResolvedValueOnce([...sampleProfiles])
      .mockResolvedValueOnce([...sampleProfiles, sampleProfiles[1]!]);
    mockSaveLaunchProfile.mockRejectedValue(new Error("db locked"));
    const lp = mountProfiles();
    await flushPromises();

    await lp.requestSelect(sampleProfiles[1]!);
    await lp.requestAddNew();

    expect(errorSpy).toHaveBeenCalledTimes(1);
    expect(lp.selected.value?.id).toBe("2");
    // 初期表示、2 件目の選択、失敗後の復帰で各 1 回ずつ
    expect(mockParseLaunchArgsForGUI).toHaveBeenCalledTimes(3);
    lp.wrapper.unmount();
  });

  it("duplicates the saved arguments of the selected profile under a numbered name", async () => {
    const created: LaunchProfileDTO = {
      id: "dup-1",
      name: "Default 2",
      arguments: "-screen-fullscreen 1",
      isDefault: false,
    };
    mockLaunchProfiles
      .mockResolvedValueOnce([...sampleProfiles])
      .mockResolvedValueOnce([...sampleProfiles, created]);
    // 未保存の名前変更は破棄し、保存済みの内容から複製する
    vi.spyOn(ElMessageBox, "confirm").mockRejectedValue("cancel");
    const lp = mountProfiles();
    await flushPromises();
    lp.form.model.name = "Unsaved rename";

    await lp.requestDuplicate();

    expect(mockSaveLaunchProfile).toHaveBeenCalledWith({
      id: "",
      name: "Default 2",
      arguments: "-screen-fullscreen 1",
      isDefault: false,
    });
    expect(lp.selected.value?.id).toBe("dup-1");
    expect(lp.form.model.name).toBe("Default 2");
    lp.wrapper.unmount();
  });

  it("deletes the selected profile and opens the remaining default", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(confirmChoice);
    mockLaunchProfiles
      .mockResolvedValueOnce([...sampleProfiles])
      .mockResolvedValue([{ ...sampleProfiles[1]!, isDefault: true }]);
    mockParseLaunchArgsForGUI.mockResolvedValue(
      parsedArgs({ screenMode: "windowed" }),
    );
    const lp = mountProfiles();
    await flushPromises();

    await lp.confirmDelete();

    expect(mockDeleteLaunchProfile).toHaveBeenCalledWith("1");
    expect(lp.selected.value?.id).toBe("2");
    expect(lp.launchArgs.value.screenMode).toBe("windowed");
    expect(lp.isDirty.value).toBe(false);
    lp.wrapper.unmount();
  });

  it("clears the editor when the last profile is deleted", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(confirmChoice);
    mockLaunchProfiles
      .mockResolvedValueOnce([...sampleProfiles])
      .mockResolvedValue([]);
    const lp = mountProfiles();
    await flushPromises();
    lp.launchArgs.value.noVr = true;

    await lp.confirmDelete();

    expect(lp.selected.value).toBeNull();
    expect(lp.launchArgs.value.noVr).toBe(false);
    lp.wrapper.unmount();
  });

  it("keeps the profile when the delete confirmation is cancelled", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockRejectedValue("cancel");
    const lp = mountProfiles();
    await flushPromises();

    await lp.confirmDelete();

    expect(mockDeleteLaunchProfile).not.toHaveBeenCalled();
    expect(lp.selected.value?.id).toBe("1");
    lp.wrapper.unmount();
  });
});
