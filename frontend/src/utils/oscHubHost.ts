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

/** True when a valid listen host is not loopback (LAN exposure warning). */
export async function oscHubListenHostShowsLanWarning(
  host: string,
): Promise<boolean> {
  if (!(await App.oscHubHostIsValid(host))) {
    return false;
  }
  return !(await App.oscHubHostIsLoopback(host));
}
