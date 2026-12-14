import { describe, expect, it } from "vitest";
import { APP_LOCALES, type AppLocale } from "../index";
import en from "./en.json";
import ja from "./ja.json";
import ko from "./ko.json";
import zhCN from "./zh-CN.json";
import zhTW from "./zh-TW.json";

const LOCALE_MESSAGES: Record<AppLocale, Record<string, unknown>> = {
  ja,
  en,
  ko,
  "zh-CN": zhCN,
  "zh-TW": zhTW,
};

function collectLeafEntries(value: unknown, prefix = ""): Map<string, unknown> {
  const out = new Map<string, unknown>();
  if (value && typeof value === "object" && !Array.isArray(value)) {
    for (const [key, nested] of Object.entries(value)) {
      const path = prefix ? `${prefix}.${key}` : key;
      for (const [leafPath, leafValue] of collectLeafEntries(nested, path)) {
        out.set(leafPath, leafValue);
      }
    }
    return out;
  }
  if (prefix) {
    out.set(prefix, value);
  }
  return out;
}

describe("i18n locale JSON parity", () => {
  const baseEntries = collectLeafEntries(LOCALE_MESSAGES.ja);
  const baseKeys = [...baseEntries.keys()].sort();

  it("covers every APP_LOCALES entry", () => {
    expect(Object.keys(LOCALE_MESSAGES).sort()).toEqual(
      [...APP_LOCALES].sort(),
    );
  });

  it.each(APP_LOCALES)(
    "%s has the exact same leaf keys as ja.json and non-empty string values",
    (locale) => {
      const entries = collectLeafEntries(LOCALE_MESSAGES[locale]);
      const keys = [...entries.keys()].sort();

      const missing = baseKeys.filter((k) => !entries.has(k));
      const extra = keys.filter((k) => !baseEntries.has(k));

      expect({ missing, extra }, `${locale}.json key drift vs ja.json`).toEqual(
        { missing: [], extra: [] },
      );

      const invalidValues: string[] = [];
      for (const [path, val] of entries) {
        if (typeof val !== "string" || val.trim().length === 0) {
          invalidValues.push(`${path}=${JSON.stringify(val)}`);
        }
      }
      expect(
        invalidValues,
        `${locale}.json must contain only non-empty strings`,
      ).toEqual([]);
    },
  );
});
