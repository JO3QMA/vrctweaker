/** Normalize OSC hub host input (trim only). */
export function normalizeOscHubHost(host: string): string {
  return host.trim();
}

/**
 * Returns parsed IP literal for a valid OSC hub host, or null when invalid.
 * Accepts IP addresses and "localhost" only (no DNS host names).
 */
export function parseOscHubHostIP(host: string): string | null {
  if (/[\n\r]/.test(host)) {
    return null;
  }
  const h = normalizeOscHubHost(host);
  if (!h || h.includes(" ")) {
    return null;
  }
  if (h.toLowerCase() === "localhost") {
    return "127.0.0.1";
  }
  if (isIPv4Literal(h) || isIPv6Literal(h)) {
    return h;
  }
  return null;
}

export function oscHubHostIsValid(host: string): boolean {
  return parseOscHubHostIP(host) !== null;
}

/** True when host is loopback-only (127.0.0.0/8, ::1, localhost). */
export function oscHubHostIsLoopback(host: string): boolean {
  const parsed = parseOscHubHostIP(host);
  if (!parsed) {
    return false;
  }
  if (parsed.toLowerCase() === "::1") {
    return true;
  }
  if (parsed.includes(":")) {
    return false;
  }
  const first = parsed.split(".")[0];
  return first === "127";
}

function isIPv4Literal(host: string): boolean {
  const m = host.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/);
  if (!m) {
    return false;
  }
  return m.slice(1).every((p) => {
    const n = Number(p);
    return n >= 0 && n <= 255;
  });
}

function isIPv6Literal(host: string): boolean {
  if (!host.includes(":")) {
    return false;
  }
  if (host.includes(".")) {
    return false;
  }
  return /^[0-9a-fA-F:]+$/.test(host);
}
