import { describe, it, expect } from "vitest";
import {
  buildWorldTagChips,
  formatWorldTagLabel,
  isInternalWorldSystemTag,
} from "../worldTags";

const identityT = (key: string) => key;

describe("worldTags", () => {
  it("strips author_tag_ prefix for display", () => {
    expect(formatWorldTagLabel("author_tag_game", identityT)).toBe("game");
    expect(formatWorldTagLabel("author_tag_quest_hub", identityT)).toBe(
      "quest hub",
    );
  });

  it("detects internal system tags", () => {
    expect(isInternalWorldSystemTag("system_world_access")).toBe(true);
    expect(isInternalWorldSystemTag("author_tag_foo")).toBe(false);
  });

  it("hides system tags when many tags are present", () => {
    const tags = [
      "author_tag_a",
      "author_tag_b",
      "author_tag_c",
      "author_tag_d",
      "system_world_access",
      "system_generated",
      "language_jpn",
      "feature_audio",
      "author_tag_e",
    ];
    const chips = buildWorldTagChips(tags, identityT);
    const labels = chips.map((c) => c.label).join(",");
    expect(labels).not.toContain("world access");
    expect(labels).toContain("e");
  });

  it("keeps system tags when the list is short", () => {
    const chips = buildWorldTagChips(
      ["author_tag_social", "system_world_access"],
      identityT,
    );
    expect(chips.some((c) => c.id === "system_world_access")).toBe(true);
  });
});
