import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount } from "@vue/test-utils";
import { defineComponent, ref } from "vue";
import { ElMessageBox } from "element-plus";
import { useLauncherUnsavedGuard } from "./useLauncherUnsavedGuard";

function mountGuard(
  isDirty: boolean,
  save = vi.fn<() => Promise<boolean>>().mockResolvedValue(true),
) {
  const dirty = ref(isDirty);
  let guard!: ReturnType<typeof useLauncherUnsavedGuard>;
  const wrapper = mount(
    defineComponent({
      setup() {
        guard = useLauncherUnsavedGuard({ isDirty: dirty, save });
        return () => null;
      },
    }),
  );
  return { ...guard, dirty, save, wrapper };
}

describe("useLauncherUnsavedGuard", () => {
  let confirmSpy: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    confirmSpy = vi.spyOn(ElMessageBox, "confirm");
  });

  it("lets the action through without prompting when there are no unsaved edits", async () => {
    const { guardUnsavedEdits, save, wrapper } = mountGuard(false);
    expect(await guardUnsavedEdits()).toBe(true);
    expect(confirmSpy).not.toHaveBeenCalled();
    expect(save).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it("prompts with save / discard choices when edits are unsaved", async () => {
    const { promptUnsavedChoice, wrapper } = mountGuard(true);
    confirmSpy.mockResolvedValue("confirm");

    expect(await promptUnsavedChoice()).toBe("save");
    expect(confirmSpy).toHaveBeenCalledWith(
      "続行する前に変更を保存しますか？",
      "未保存の変更",
      expect.objectContaining({
        confirmButtonText: "保存して続行",
        cancelButtonText: "破棄",
        distinguishCancelAndClose: true,
        type: "warning",
      }),
    );
    wrapper.unmount();
  });

  it("saves and continues when the user chooses save", async () => {
    const { guardUnsavedEdits, save, wrapper } = mountGuard(true);
    confirmSpy.mockResolvedValue("confirm");

    expect(await guardUnsavedEdits()).toBe(true);
    expect(save).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it("stops when the user chooses save but saving fails", async () => {
    const save = vi.fn<() => Promise<boolean>>().mockResolvedValue(false);
    const { guardUnsavedEdits, wrapper } = mountGuard(true, save);
    confirmSpy.mockResolvedValue("confirm");

    expect(await guardUnsavedEdits()).toBe(false);
    expect(save).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it("discards and continues when the user cancels", async () => {
    const { guardUnsavedEdits, save, wrapper } = mountGuard(true);
    confirmSpy.mockRejectedValue("cancel");

    expect(await guardUnsavedEdits()).toBe(true);
    expect(save).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it("stops when the user closes the prompt", async () => {
    const { guardUnsavedEdits, save, wrapper } = mountGuard(true);
    confirmSpy.mockRejectedValue("close");

    expect(await guardUnsavedEdits()).toBe(false);
    expect(save).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it("re-evaluates the dirty state for every guarded action", async () => {
    const { guardUnsavedEdits, dirty, wrapper } = mountGuard(true);
    dirty.value = false;

    expect(await guardUnsavedEdits()).toBe(true);
    expect(confirmSpy).not.toHaveBeenCalled();
    wrapper.unmount();
  });
});
