/**
 * Normalize a bio link for API validation (lowercase scheme/host, strip default
 * port, canonical href). Must stay aligned with `contracts/self_profile_bio_link.json`
 * and Go `usecase.canonicalizeSelfProfileBioLink`.
 */
export function normalizeSelfProfileBioLink(raw: string): string | null {
  const s = raw.trim();
  if (!s) return null;
  if (/[\r\n]/.test(s)) return null;
  try {
    const u = new URL(s);
    if (u.protocol !== "http:" && u.protocol !== "https:") return null;
    if (!u.hostname) return null;
    return u.href;
  } catch {
    return null;
  }
}
