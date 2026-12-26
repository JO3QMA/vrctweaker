import type { SafeHttpHref } from "./safeHttpUrl";
import { openValidatedExternalHttpUrl } from "./openExternalHttpUrl";
import { formatError } from "./formatError";
import { showToast } from "./showToast";

/** Opens a validated http(s) href and surfaces failures with i18n toasts. */
export async function openExternalHttpUrlWithToast(
  href: SafeHttpHref,
  openExternalUrlError: string,
): Promise<void> {
  try {
    const opened = await openValidatedExternalHttpUrl(href);
    if (!opened) {
      showToast.warning(openExternalUrlError);
    }
  } catch (e: unknown) {
    showToast.error(formatError(e, openExternalUrlError));
  }
}
