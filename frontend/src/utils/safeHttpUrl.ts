/**
 * Validates untrusted URLs (e.g. VRChat profile fields) for safe external navigation.
 * Only http: and https: with a host are allowed.
 */

declare const safeHttpHrefBrand: unique symbol;

/** An href produced by {@link parseSafeHttpUrl}. */
export type SafeHttpHref = string & { readonly [safeHttpHrefBrand]: true };

export type SafeHttpUrl =
  { ok: true; href: SafeHttpHref } | { ok: false; raw: string };

/** Adds https when scheme is omitted; rejects other schemes (ftp, mailto, javascript, …). */
export function normalizeHttpOrHttpsUrl(raw: string): string | null {
  const trimmed = raw.trim();
  if (!trimmed) {
    return null;
  }
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(trimmed)) {
    if (!/^https?:\/\//i.test(trimmed)) {
      return null;
    }
    return trimmed;
  }
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed)) {
    const afterColon = trimmed.slice(trimmed.indexOf(":") + 1);
    if (/^\d+(\/|$|[?#])/.test(afterColon)) {
      return `https://${trimmed}`;
    }
    return null;
  }
  return /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`;
}

export function parseSafeHttpUrlAllowSchemeless(raw: string): SafeHttpUrl {
  const normalized = normalizeHttpOrHttpsUrl(raw);
  if (!normalized) {
    return { ok: false, raw: raw.trim() };
  }
  return parseSafeHttpUrl(normalized);
}

export function parseSafeHttpUrl(raw: string): SafeHttpUrl {
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: false, raw: trimmed };
  }
  try {
    const u = new URL(trimmed);
    if (u.protocol !== "https:" && u.protocol !== "http:") {
      return { ok: false, raw: trimmed };
    }
    if (!u.hostname) {
      return { ok: false, raw: trimmed };
    }
    return { ok: true, href: u.href as SafeHttpHref };
  } catch {
    return { ok: false, raw: trimmed };
  }
}

export function isSafeHttpUrl(raw: string): boolean {
  return parseSafeHttpUrl(raw).ok;
}
