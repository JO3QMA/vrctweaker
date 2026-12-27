/** Stable backend sentinels for OSC hub errors → i18n keys under oscHub.errors.* */

export type OscHubUserErrorKey =
  | "portInUse"
  | "invalidHost"
  | "listenHostNotLoopback"
  | "invalidPort"
  | "loopTarget"
  | "alreadyRunning"
  | "notRunning"
  | "generic";

export function classifyOscHubError(raw: unknown): OscHubUserErrorKey {
  const msg =
    typeof raw === "string"
      ? raw
      : raw instanceof Error
        ? raw.message
        : String(raw ?? "");
  if (msg.includes("oscHubPortInUse")) return "portInUse";
  if (msg.includes("oscHubListenHostNotLoopback"))
    return "listenHostNotLoopback";
  if (msg.includes("oscHubInvalidHost")) return "invalidHost";
  if (msg.includes("oscHubInvalidPort")) return "invalidPort";
  if (msg.includes("oscHubLoopTarget")) return "loopTarget";
  if (msg.includes("oscHubAlreadyRunning")) return "alreadyRunning";
  if (msg.includes("oscHubNotRunning")) return "notRunning";
  return "generic";
}

export function oscHubErrorI18nKey(
  raw: unknown,
): `oscHub.errors.${OscHubUserErrorKey}` {
  return `oscHub.errors.${classifyOscHubError(raw)}`;
}
