import type { FormItemRule } from "element-plus";
import type { ComposerTranslation } from "vue-i18n";
import { App } from "../wails/app";

export function makeOscHubHostRule(t: ComposerTranslation): FormItemRule {
  return {
    asyncValidator: async (_rule, value) => {
      const ok = await App.oscHubHostIsValid(String(value ?? ""));
      if (!ok) {
        throw new Error(t("oscHub.errors.invalidHost"));
      }
    },
    trigger: "blur",
  };
}

export function makeOscHubListenHostRule(t: ComposerTranslation): FormItemRule {
  return {
    asyncValidator: async (_rule, value) => {
      const host = String(value ?? "");
      if (await App.oscHubHostIsLoopback(host)) {
        return;
      }
      if (await App.oscHubHostIsValid(host)) {
        throw new Error(t("oscHub.errors.listenHostNotLoopback"));
      }
      throw new Error(t("oscHub.errors.invalidHost"));
    },
    trigger: "blur",
  };
}
