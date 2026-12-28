/**
 * Browser-safe OSC hub host validation mock helpers shared between Playwright's
 * `mock-wails.ts` init script, Storybook stories, and Vitest contract tests.
 *
 * Keep `createOscHubHostMockHelpers` completely self-contained (plain ES2020 JS,
 * no outer closures or imports) because `mock-wails.ts` embeds it verbatim via
 * `createOscHubHostMockHelpers.toString()`.
 */
export function createOscHubHostMockHelpers() {
  const ipv4OctetPattern = /^(0|[1-9][0-9]{0,2})$/;
  const ipv6GroupPattern = /^[0-9a-fA-F]{1,4}$/;

  function parseIPv4(s) {
    const parts = s.split(".");
    if (parts.length !== 4) return null;
    const out = [];
    for (let i = 0; i < 4; i++) {
      if (!ipv4OctetPattern.test(parts[i])) return null;
      const n = Number(parts[i]);
      if (n < 0 || n > 255) return null;
      out.push(n);
    }
    return out;
  }

  function parseIPv6(s) {
    if (s.includes("%") || s.includes("[") || s.includes("]")) return null;
    const halves = s.split("::");
    if (halves.length > 2) return null;

    const leftBytes = [];
    if (halves[0] !== "") {
      const leftParts = halves[0].split(":");
      for (let i = 0; i < leftParts.length; i++) {
        const part = leftParts[i];
        if (
          halves.length === 1 &&
          i === leftParts.length - 1 &&
          part.includes(".")
        ) {
          const v4 = parseIPv4(part);
          if (!v4) return null;
          leftBytes.push(v4[0], v4[1], v4[2], v4[3]);
          continue;
        }
        if (!ipv6GroupPattern.test(part)) return null;
        const v = parseInt(part, 16);
        leftBytes.push((v >> 8) & 0xff, v & 0xff);
      }
    }

    if (halves.length === 1) {
      return leftBytes.length === 16 ? leftBytes : null;
    }

    const rightBytes = [];
    if (halves[1] !== "") {
      const rightParts = halves[1].split(":");
      for (let i = 0; i < rightParts.length; i++) {
        const part = rightParts[i];
        if (i === rightParts.length - 1 && part.includes(".")) {
          const v4 = parseIPv4(part);
          if (!v4) return null;
          rightBytes.push(v4[0], v4[1], v4[2], v4[3]);
          continue;
        }
        if (!ipv6GroupPattern.test(part)) return null;
        const v = parseInt(part, 16);
        rightBytes.push((v >> 8) & 0xff, v & 0xff);
      }
    }

    const missing = 16 - leftBytes.length - rightBytes.length;
    if (missing < 2) return null;
    const out = leftBytes.slice();
    for (let i = 0; i < missing; i++) out.push(0);
    for (let i = 0; i < rightBytes.length; i++) out.push(rightBytes[i]);
    return out;
  }

  function parseOscHubHostIP(host) {
    const raw = String(host ?? "");
    if (raw.includes("\n") || raw.includes("\r")) return null;
    const h = raw.trim();
    if (!h || h.includes(" ")) return null;
    if (h.toLowerCase() === "localhost") {
      return [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 127, 0, 0, 1];
    }
    if (h.includes(":")) {
      return parseIPv6(h);
    }
    if (h.includes(".")) {
      const v4 = parseIPv4(h);
      if (!v4) return null;
      return [
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0xff,
        0xff,
        v4[0],
        v4[1],
        v4[2],
        v4[3],
      ];
    }
    return null;
  }

  function isIPv4Mapped(b) {
    for (let i = 0; i < 10; i++) {
      if (b[i] !== 0) return false;
    }
    return b[10] === 0xff && b[11] === 0xff;
  }

  function oscHubHostIsValid(host) {
    return parseOscHubHostIP(host) !== null;
  }

  function oscHubHostIsLoopback(host) {
    const b = parseOscHubHostIP(host);
    if (!b) return false;
    if (isIPv4Mapped(b)) {
      return b[12] === 127;
    }
    for (let i = 0; i < 15; i++) {
      if (b[i] !== 0) return false;
    }
    return b[15] === 1;
  }

  return {
    oscHubHostIsValid,
    oscHubHostIsLoopback,
  };
}
