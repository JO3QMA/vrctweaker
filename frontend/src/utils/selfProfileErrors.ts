/** Stable Go sentinel from usecase.ErrSelfProfileBioSavedPronounsFailed. */
const SELF_PROFILE_PARTIAL_BIO_SENTINEL =
  "self profile: bio and links saved; pronouns update failed";

export function isSelfProfilePartialSaveError(e: unknown): boolean {
  const msg = errorMessage(e);
  return msg.includes(SELF_PROFILE_PARTIAL_BIO_SENTINEL);
}

function errorMessage(e: unknown): string {
  if (typeof e === "string") return e;
  if (e instanceof Error) return e.message;
  if (e && typeof e === "object" && "message" in e) {
    const m = (e as { message: unknown }).message;
    if (typeof m === "string") return m;
  }
  return "";
}
