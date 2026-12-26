import { describe, expect, it } from "vitest";
import {
  isSafeHttpUrl,
  normalizeHttpOrHttpsUrl,
  parseSafeHttpUrl,
  parseSafeHttpUrlAllowSchemeless,
} from "../safeHttpUrl";

describe("parseSafeHttpUrl", () => {
  it("accepts https and http URLs", () => {
    expect(parseSafeHttpUrl("https://example.com/x")).toEqual({
      ok: true,
      href: "https://example.com/x",
    });
    expect(parseSafeHttpUrl("http://example.com")).toEqual({
      ok: true,
      href: "http://example.com/",
    });
  });

  it("trims whitespace", () => {
    expect(parseSafeHttpUrl("  https://a.test  ")).toEqual({
      ok: true,
      href: "https://a.test/",
    });
  });

  it("rejects javascript and data URLs", () => {
    expect(parseSafeHttpUrl("javascript:alert(1)").ok).toBe(false);
    expect(parseSafeHttpUrl("data:text/html,x").ok).toBe(false);
  });

  it("rejects empty and relative URLs", () => {
    expect(parseSafeHttpUrl("").ok).toBe(false);
    expect(parseSafeHttpUrl("/only-path").ok).toBe(false);
    expect(parseSafeHttpUrl("http://:80").ok).toBe(false);
  });
});

describe("normalizeHttpOrHttpsUrl", () => {
  it("adds https when scheme is omitted", () => {
    expect(normalizeHttpOrHttpsUrl("example.com/x")).toBe(
      "https://example.com/x",
    );
  });

  it("rejects other schemes", () => {
    expect(normalizeHttpOrHttpsUrl("ftp://x")).toBeNull();
    expect(normalizeHttpOrHttpsUrl("javascript:alert(1)")).toBeNull();
  });

  it("adds https for host:port URLs without a scheme", () => {
    expect(normalizeHttpOrHttpsUrl("example.com:8080/profile")).toBe(
      "https://example.com:8080/profile",
    );
    expect(normalizeHttpOrHttpsUrl("localhost:3000")).toBe(
      "https://localhost:3000",
    );
  });
});

describe("parseSafeHttpUrlAllowSchemeless", () => {
  it("accepts schemeless hosts", () => {
    expect(parseSafeHttpUrlAllowSchemeless("twitter.com/user")).toEqual({
      ok: true,
      href: "https://twitter.com/user",
    });
  });
});

describe("isSafeHttpUrl", () => {
  it("mirrors parseSafeHttpUrl", () => {
    expect(isSafeHttpUrl("https://ok")).toBe(true);
    expect(isSafeHttpUrl("vbscript:foo")).toBe(false);
  });
});
