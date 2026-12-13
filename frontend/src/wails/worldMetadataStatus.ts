/** Matches Go `usecase.WorldMetadataStatus` values exposed on WorldDetailDTO. */
export const WORLD_METADATA_STATUS = {
  ok: "ok",
  cached: "cached",
  notAuthenticated: "not_authenticated",
  sessionExpired: "session_expired",
  unavailable: "unavailable",
} as const;

export type WorldMetadataStatus =
  (typeof WORLD_METADATA_STATUS)[keyof typeof WORLD_METADATA_STATUS];
