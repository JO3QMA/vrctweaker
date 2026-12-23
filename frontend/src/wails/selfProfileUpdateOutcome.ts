/** Matches Go `wailsapp.SelfProfileUpdateOutcome*` values exposed on SelfProfileUpdateResultDTO. */
export const SELF_PROFILE_UPDATE_OUTCOME = {
  saved: "saved",
  partialBioSaved: "partial_bio_saved",
} as const;

export type SelfProfileUpdateOutcome =
  (typeof SELF_PROFILE_UPDATE_OUTCOME)[keyof typeof SELF_PROFILE_UPDATE_OUTCOME];
