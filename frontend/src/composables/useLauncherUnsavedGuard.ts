import type { Ref } from "vue";
import { useI18n } from "vue-i18n";
import { onBeforeRouteLeave } from "vue-router";
import { ElMessageBox } from "element-plus";

/** 未保存確認ダイアログの選択肢。`discard` は編集を破棄して続行、`cancel` は現在のまま留まる。 */
export type UnsavedChoice = "save" | "discard" | "cancel";

export interface UseLauncherUnsavedGuardOptions {
  isDirty: Readonly<Ref<boolean>>;
  /** 「保存して続行」のときに使う明示保存。成否を返す。 */
  save: () => Promise<boolean>;
}

/**
 * Unsaved launch profile edits のガード。
 * プロファイル切り替え・作成・複製の前確認と、Launcher 以外へのルート離脱時の確認を担う。
 */
export function useLauncherUnsavedGuard(
  options: UseLauncherUnsavedGuardOptions,
) {
  const { t } = useI18n();

  async function promptUnsavedChoice(): Promise<UnsavedChoice> {
    try {
      await ElMessageBox.confirm(
        t("launcher.unsavedSwitchMessage"),
        t("launcher.unsavedSwitchTitle"),
        {
          confirmButtonText: t("launcher.saveAndContinue"),
          cancelButtonText: t("launcher.discardAndContinue"),
          distinguishCancelAndClose: true,
          type: "warning",
        },
      );
      return "save";
    } catch (action) {
      if (action === "cancel") return "discard";
      return "cancel";
    }
  }

  /** 未保存なら確認し、続行してよいときに true を返す（キャンセルや保存失敗は false）。 */
  async function guardUnsavedEdits(): Promise<boolean> {
    if (!options.isDirty.value) return true;
    const choice = await promptUnsavedChoice();
    if (choice === "cancel") return false;
    if (choice === "save") return await options.save();
    return true;
  }

  onBeforeRouteLeave(async (_to, _from, next) => {
    if (!options.isDirty.value) {
      next();
      return;
    }
    const choice = await promptUnsavedChoice();
    if (choice === "cancel") {
      next(false);
      return;
    }
    if (choice === "save") {
      const saved = await options.save();
      if (!saved) {
        next(false);
        return;
      }
    }
    next();
  });

  return { promptUnsavedChoice, guardUnsavedEdits };
}
