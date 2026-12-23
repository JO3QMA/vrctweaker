/**
 * Browser-safe launch-join mock helpers shared between Playwright's
 * `mock-wails.ts` init script and Vitest contract tests.
 *
 * Keep `createLaunchJoinMockHelpers` completely self-contained (plain ES2020 JS,
 * no outer closures or imports) because `mock-wails.ts` embeds it verbatim via
 * `createLaunchJoinMockHelpers.toString()`.
 */
export function createLaunchJoinMockHelpers() {
  const launchURLPrefix = "vrchat://launch?id=";
  const worldIDPattern =
    /^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
  const userIDPattern =
    /^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
  const groupIDPattern =
    /^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
  const instanceIDPattern = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;
  const validRegions = { jp: true, use: true, usw: true, eu: true };

  function emptyJoinFields() {
    return {
      joinWorldId: "",
      instanceId: "",
      instanceType: "",
      instanceRegion: "",
      instanceOwnerId: "",
      groupAccessType: "",
    };
  }

  function extractParenContent(seg) {
    const start = seg.indexOf("(");
    const end = seg.lastIndexOf(")");
    if (start < 0 || end <= start) return "";
    return seg.slice(start + 1, end).trim();
  }

  function validateLaunchJoinFields(dto) {
    if (!dto) return null;
    const world = String(dto.joinWorldId || "").trim();
    if (!world) return null;
    if (!worldIDPattern.test(world)) return "invalid world id";

    const instType = String(dto.instanceType || "").trim() || "public";
    const instanceId = String(dto.instanceId || "").trim();
    if (instanceId && !instanceIDPattern.test(instanceId)) {
      return "invalid instance id";
    }
    const region = String(dto.instanceRegion || "").trim();
    if (region && !validRegions[region]) {
      return "invalid instance region";
    }
    const owner = String(dto.instanceOwnerId || "").trim();
    if (instType === "public") {
      return null;
    }
    if (
      instType === "friendsPlus" ||
      instType === "friends" ||
      instType === "invitePlus" ||
      instType === "invite"
    ) {
      if (!userIDPattern.test(owner)) return "invalid owner user id";
      return null;
    }
    if (instType === "group") {
      if (!groupIDPattern.test(owner)) return "invalid group id";
      const access = String(dto.groupAccessType || "").trim() || "members";
      if (access === "members" || access === "public" || access === "plus") {
        return null;
      }
      return "invalid group access type";
    }
    return "invalid instance type";
  }

  function buildLaunchJoinURL(dto) {
    if (!dto) return "";
    const world = String(dto.joinWorldId || "").trim();
    if (!world) return "";
    if (validateLaunchJoinFields(dto)) return "";

    const instanceId = String(dto.instanceId || "").trim() || "12345";
    const instType = String(dto.instanceType || "").trim() || "public";
    const owner = String(dto.instanceOwnerId || "").trim();
    const tags = [];

    if (instType === "friendsPlus") {
      tags.push("hidden(" + owner + ")");
    } else if (instType === "friends") {
      tags.push("friends(" + owner + ")");
    } else if (instType === "invite") {
      tags.push("private(" + owner + ")");
    } else if (instType === "invitePlus") {
      tags.push("private(" + owner + ")", "canRequestInvite");
    } else if (instType === "group") {
      tags.push("group(" + owner + ")");
      const access = String(dto.groupAccessType || "").trim();
      if (access === "public") tags.push("groupAccessType(public)");
      else if (access === "plus") tags.push("groupAccessType(plus)");
    }

    const region = String(dto.instanceRegion || "").trim();
    if (region) tags.push("region(" + region + ")");

    let loc = world + ":" + instanceId;
    if (tags.length > 0) loc += "~" + tags.join("~");
    return launchURLPrefix + loc;
  }

  function parseLaunchJoinLocation(location) {
    const out = emptyJoinFields();
    const loc = String(location || "").trim();
    if (!loc) throw new Error("empty location");
    if (!loc.startsWith("wrld_")) throw new Error("not a world location");

    const colon = loc.indexOf(":");
    if (colon <= 0) throw new Error("missing instance");
    const world = loc.slice(0, colon);
    if (!worldIDPattern.test(world)) throw new Error("invalid world id");
    out.joinWorldId = world;

    const rest = loc.slice(colon + 1).trim();
    if (!rest) throw new Error("missing instance id");
    const tilde = rest.indexOf("~");
    const shortName = tilde < 0 ? rest : rest.slice(0, tilde).trim();
    const segmentPart = tilde < 0 ? "" : rest.slice(tilde + 1);
    if (!shortName) throw new Error("empty instance short name");
    if (!instanceIDPattern.test(shortName)) {
      throw new Error("invalid instance short name");
    }
    out.instanceId = shortName;
    out.instanceType = "public";

    const segments = segmentPart ? segmentPart.split("~") : [];
    let hasPrivate = false;
    let hasCanRequest = false;
    for (let i = 0; i < segments.length; i++) {
      const seg = segments[i];
      const lower = seg.toLowerCase().trim();
      if (!lower) continue;

      if (lower.startsWith("region(") && lower.endsWith(")")) {
        let r = lower.slice("region(".length, lower.length - 1).trim();
        if (r === "us") r = "use";
        if (validRegions[r]) out.instanceRegion = r;
        continue;
      }
      if (
        lower === "canrequestinvite" ||
        lower.startsWith("canrequestinvite(")
      ) {
        hasCanRequest = true;
        continue;
      }
      if (lower.startsWith("hidden(")) {
        const owner = extractParenContent(seg);
        if (!userIDPattern.test(owner)) {
          throw new Error("invalid owner user id");
        }
        out.instanceType = "friendsPlus";
        out.instanceOwnerId = owner;
        continue;
      }
      if (lower.startsWith("friends(")) {
        const owner = extractParenContent(seg);
        if (!userIDPattern.test(owner)) {
          throw new Error("invalid owner user id");
        }
        out.instanceType = "friends";
        out.instanceOwnerId = owner;
        continue;
      }
      if (lower.startsWith("private(")) {
        hasPrivate = true;
        const owner = extractParenContent(seg);
        if (!userIDPattern.test(owner)) {
          throw new Error("invalid owner user id");
        }
        out.instanceType = "invite";
        out.instanceOwnerId = owner;
        continue;
      }
      if (lower.startsWith("group(")) {
        const owner = extractParenContent(seg);
        if (!groupIDPattern.test(owner)) {
          throw new Error("invalid group id");
        }
        out.instanceType = "group";
        out.instanceOwnerId = owner;
        continue;
      }
      if (
        lower.startsWith("groupaccesstype(") &&
        out.instanceType === "group"
      ) {
        const access = extractParenContent(seg).toLowerCase().trim();
        if (access === "public") out.groupAccessType = "public";
        else if (access === "plus") out.groupAccessType = "plus";
        else out.groupAccessType = "members";
      }
    }

    if (hasCanRequest && hasPrivate) {
      out.instanceType = "invitePlus";
    }
    if (out.instanceType !== "group") {
      out.groupAccessType = "";
    } else if (!out.groupAccessType) {
      out.groupAccessType = "members";
    }
    if (out.instanceRegion === "us") {
      out.instanceRegion = "use";
    }
    return out;
  }

  function parseLaunchJoinInput(raw) {
    const s = String(raw || "").trim();
    if (!s) throw new Error("empty input");
    const lower = s.toLowerCase();
    if (lower.startsWith("vrchat://launch")) {
      const u = new URL(s);
      if (
        u.protocol.toLowerCase() !== "vrchat:" ||
        u.hostname.toLowerCase() !== "launch"
      ) {
        throw new Error("unrecognized launch url");
      }
      const id = String(u.searchParams.get("id") || "").trim();
      if (!id) throw new Error("missing id");
      return parseLaunchJoinLocation(id);
    }
    if (lower.startsWith("http://") || lower.startsWith("https://")) {
      const u = new URL(s);
      if (
        u.hostname.toLowerCase() === "vrchat.com" &&
        u.pathname.startsWith("/home/launch")
      ) {
        const world = u.searchParams.get("worldId") || "";
        const inst = u.searchParams.get("instanceId") || "";
        if (!world || !inst) throw new Error("missing query params");
        return parseLaunchJoinLocation(world + ":" + inst);
      }
      throw new Error("unrecognized launch url");
    }
    return parseLaunchJoinLocation(s);
  }

  function isLaunchURLToken(tok) {
    return String(tok || "")
      .trim()
      .toLowerCase()
      .startsWith("vrchat://launch");
  }

  function tokenizeLaunchArgs(text) {
    const out = [];
    let cur = "";
    let inDouble = false;
    let inSingle = false;
    for (let i = 0; i < text.length; i++) {
      const ch = text[i];
      if (inDouble) {
        if (ch === '"') {
          inDouble = false;
          out.push(cur);
          cur = "";
        } else {
          cur += ch;
        }
      } else if (inSingle) {
        if (ch === "'") {
          inSingle = false;
          out.push(cur);
          cur = "";
        } else {
          cur += ch;
        }
      } else if (ch === '"') {
        inDouble = true;
        cur = "";
      } else if (ch === "'") {
        inSingle = true;
        cur = "";
      } else if (ch === " " || ch === "\t") {
        if (cur.length > 0) {
          out.push(cur);
          cur = "";
        }
      } else {
        cur += ch;
      }
    }
    if (cur.length > 0) out.push(cur);
    return out;
  }

  function stripOuterQuotes(v) {
    if (
      v.length >= 2 &&
      ((v[0] === '"' && v[v.length - 1] === '"') ||
        (v[0] === "'" && v[v.length - 1] === "'"))
    ) {
      return v.slice(1, -1);
    }
    return v;
  }

  function omitLaunchURLTokensFromCustom(custom) {
    const trimmed = String(custom || "").trim();
    if (!trimmed) return "";
    const kept = [];
    const parts = trimmed.split(/\s+/);
    for (let i = 0; i < parts.length; i++) {
      if (!isLaunchURLToken(stripOuterQuotes(parts[i]))) {
        kept.push(parts[i]);
      }
    }
    return kept.join(" ").trim();
  }

  return {
    validateLaunchJoinFields,
    buildLaunchJoinURL,
    parseLaunchJoinLocation,
    parseLaunchJoinInput,
    isLaunchURLToken,
    tokenizeLaunchArgs,
    omitLaunchURLTokensFromCustom,
  };
}
