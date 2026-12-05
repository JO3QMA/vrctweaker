import { computed, onBeforeUnmount, onMounted, ref, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessageBox, type FormInstance } from "element-plus";
import { App, type LaunchProfileDTO } from "../wails/app";
import {
  VT_BUTTON_DANGER_CONFIRM_CLASS,
  VT_BUTTON_SECONDARY_CANCEL_CLASS,
} from "../components/vtButtonClasses";
import { formatError } from "../utils/formatError";
import { sanitizeLaunchArgs } from "../utils/launcherLaunchArgs";
import {
  isLaunchProfileEditDirty,
  nextDefaultLaunchProfileName,
  type LaunchProfileEditSnapshot,
} from "../utils/launcherProfileEdits";
import { showToast } from "../utils/showToast";
import { useLauncherArgsEditor } from "./useLauncherArgsEditor";
import { useLauncherUnsavedGuard } from "./useLauncherUnsavedGuard";

export interface UseLauncherProfilesOptions {
  /** 起動引数を含む `el-form` の ref。保存・起動前の検証に使う。 */
  formRef: Ref<FormInstance | undefined>;
}

/**
 * Launcher 画面の状態。Launch profile の一覧・選択と、作成・複製・削除・保存・起動を行う。
 * 起動引数の編集状態は `useLauncherArgsEditor`、未保存確認は `useLauncherUnsavedGuard` に委ねる。
 */
export function useLauncherProfiles(options: UseLauncherProfilesOptions) {
  const { t } = useI18n();

  const profiles = ref<LaunchProfileDTO[]>([]);
  const selected = ref<LaunchProfileDTO | null>(null);
  const editor = useLauncherArgsEditor({ selected, formRef: options.formRef });
  /** Bumped on state-changing save/create; skip post-await updates after unmount. */
  let profileSaveGen = 0;
  const savedSnapshot = ref<LaunchProfileEditSnapshot | null>(null);

  function showSaveError(e: unknown) {
    showToast.error(formatError(e, t("launcher.errSave")));
  }

  const currentSnapshot = computed((): LaunchProfileEditSnapshot | null => {
    if (!selected.value) return null;
    return {
      profileId: selected.value.id,
      name: selected.value.name,
      isDefault: selected.value.isDefault,
      launchArgs: { ...editor.launchArgs.value },
      valueOptionsEnabled: { ...editor.valueOptionsEnabled },
    };
  });

  /** Unsaved launch profile edits があるかどうか（最後に保存または読み込んだ内容との差分）。 */
  const isDirty = computed(() =>
    isLaunchProfileEditDirty(savedSnapshot.value, currentSnapshot.value),
  );

  function captureSnapshot() {
    if (!currentSnapshot.value) {
      savedSnapshot.value = null;
      return;
    }
    savedSnapshot.value = {
      ...currentSnapshot.value,
      launchArgs: { ...currentSnapshot.value.launchArgs },
      valueOptionsEnabled: { ...currentSnapshot.value.valueOptionsEnabled },
    };
  }

  async function openProfile(p: LaunchProfileDTO) {
    savedSnapshot.value = null;
    selected.value = { ...p };
    editor.loadLaunchArgs(await App.parseLaunchArgsForGUI(p.arguments));
    captureSnapshot();
  }

  onMounted(async () => {
    profiles.value = await App.launchProfiles();
    if (profiles.value.length > 0 && !selected.value) {
      const p = profiles.value.find((p) => p.isDefault) ?? profiles.value[0];
      await openProfile(p);
    }
  });

  onBeforeUnmount(() => {
    profileSaveGen += 1;
  });

  async function requestSelect(p: LaunchProfileDTO) {
    if (selected.value?.id === p.id && selected.value?.name === p.name) return;
    const ok = await guardUnsavedEdits();
    if (!ok) return;
    await openProfile(p);
  }

  /** Launch profile create: 既定の表示名で即保存し、作成された行を選択する。 */
  async function requestAddNew() {
    const previousId = selected.value?.id ?? "";
    const ok = await guardUnsavedEdits();
    if (!ok) return;

    const beforeIds = new Set(profiles.value.map((p) => p.id));
    const name = nextDefaultLaunchProfileName(
      t("launcher.newProfileDefaultName"),
      profiles.value.map((p) => p.name),
    );
    const gen = ++profileSaveGen;
    try {
      await App.saveLaunchProfile({
        id: "",
        name,
        arguments: "",
        isDefault: profiles.value.length === 0,
      });
      if (gen !== profileSaveGen) return;
      profiles.value = await App.launchProfiles();
      if (gen !== profileSaveGen) return;
      const created =
        profiles.value.find((p) => !beforeIds.has(p.id)) ??
        profiles.value.find((p) => p.name === name);
      if (created) {
        await openProfile(created);
        if (gen !== profileSaveGen) return;
      } else if (profiles.value.length > 0) {
        const fallback =
          profiles.value.find((p) => p.isDefault) ?? profiles.value[0];
        await openProfile(fallback);
        if (gen !== profileSaveGen) return;
      }
    } catch (e) {
      if (gen !== profileSaveGen) return;
      showSaveError(e);
      try {
        profiles.value = await App.launchProfiles();
      } catch (listErr) {
        if (gen !== profileSaveGen) return;
        showSaveError(listErr);
        return;
      }
      if (gen !== profileSaveGen) return;
      if (!previousId) return;
      const prev = profiles.value.find((p) => p.id === previousId);
      if (prev) {
        await openProfile(prev);
        if (gen !== profileSaveGen) return;
      }
    }
  }

  /** Launch profile duplicate: 選択中の保存済み内容を引き継いで即保存する。 */
  async function requestDuplicate() {
    if (!selected.value?.id) return;
    const sourceId = selected.value.id;
    const ok = await guardUnsavedEdits();
    if (!ok) return;

    const source = profiles.value.find((p) => p.id === sourceId);
    if (!source) {
      showSaveError(new Error(t("launcher.errProfileNotFound")));
      return;
    }

    const beforeIds = new Set(profiles.value.map((p) => p.id));
    const name = nextDefaultLaunchProfileName(
      source.name,
      profiles.value.map((p) => p.name),
    );
    const gen = ++profileSaveGen;
    try {
      await App.saveLaunchProfile({
        id: "",
        name,
        arguments: source.arguments,
        isDefault: false,
      });
      if (gen !== profileSaveGen) return;
      profiles.value = await App.launchProfiles();
      if (gen !== profileSaveGen) return;
      const created =
        profiles.value.find((p) => !beforeIds.has(p.id)) ??
        profiles.value.find((p) => p.name === name);
      if (created) {
        await openProfile(created);
        if (gen !== profileSaveGen) return;
      } else if (profiles.value.length > 0) {
        const fallback =
          profiles.value.find((p) => p.isDefault) ?? profiles.value[0];
        await openProfile(fallback);
        if (gen !== profileSaveGen) return;
      }
    } catch (e) {
      if (gen !== profileSaveGen) return;
      showSaveError(e);
      try {
        profiles.value = await App.launchProfiles();
      } catch (listErr) {
        if (gen !== profileSaveGen) return;
        showSaveError(listErr);
        return;
      }
      if (gen !== profileSaveGen) return;
      const prev = profiles.value.find((p) => p.id === sourceId);
      if (prev) {
        await openProfile(prev);
        if (gen !== profileSaveGen) return;
      } else if (profiles.value.length > 0) {
        const fallback =
          profiles.value.find((p) => p.isDefault) ?? profiles.value[0];
        await openProfile(fallback);
        if (gen !== profileSaveGen) return;
      }
    }
  }

  async function confirmDelete() {
    if (!selected.value?.id) return;
    try {
      await ElMessageBox.confirm(
        t("launcher.deleteConfirm", { name: selected.value.name }),
        t("common.confirm"),
        {
          confirmButtonText: t("launcher.deleteOk"),
          cancelButtonText: t("common.cancel"),
          type: "warning",
          confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
          cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
        },
      );
    } catch {
      return;
    }
    await App.deleteLaunchProfile(selected.value.id);
    selected.value = null;
    savedSnapshot.value = null;
    editor.resetLaunchArgs();
    profiles.value = await App.launchProfiles();
    if (profiles.value.length > 0) {
      const p = profiles.value.find((pr) => pr.isDefault) ?? profiles.value[0];
      await openProfile(p);
    }
  }

  /** 明示保存。成功したら true を返し、Unsaved launch profile edits を解消する。 */
  async function save(): Promise<boolean> {
    if (!(await editor.validateAndApplyEdits())) return false;
    const gen = ++profileSaveGen;
    try {
      const argsStr = await App.mergeLaunchArgsForGUI(
        sanitizeLaunchArgs(editor.launchArgs.value, editor.valueOptionsEnabled),
      );
      await App.saveLaunchProfile({
        ...selected.value!,
        arguments: argsStr,
      });
      if (gen !== profileSaveGen) return false;
      profiles.value = await App.launchProfiles();
      if (gen !== profileSaveGen) return false;
      const id = selected.value!.id;
      const refreshed = profiles.value.find((p) =>
        id ? p.id === id : p.name === selected.value!.name,
      );
      if (!refreshed) {
        showSaveError(new Error(t("launcher.errProfileNotFound")));
        return false;
      }
      await openProfile(refreshed);
      if (gen !== profileSaveGen) return false;
      return true;
    } catch (e) {
      if (gen !== profileSaveGen) return false;
      showSaveError(e);
      return false;
    }
  }

  /** Profile launch: 保存を強制せず、編集中の引数で VRChat を起動する。 */
  async function launch() {
    if (!(await editor.validateAndApplyEdits())) return;
    const argsStr = await App.mergeLaunchArgsForGUI(
      sanitizeLaunchArgs(editor.launchArgs.value, editor.valueOptionsEnabled),
    );
    await App.launchVRChatWithArgs(argsStr, selected.value!.id ?? "");
  }

  const { guardUnsavedEdits } = useLauncherUnsavedGuard({ isDirty, save });

  return {
    profiles,
    selected,
    isDirty,
    requestSelect,
    requestAddNew,
    requestDuplicate,
    confirmDelete,
    save,
    launch,
    ...editor,
  };
}
