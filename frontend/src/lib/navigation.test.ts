import { describe, expect, it } from "vitest";
import { safeNext } from "./navigation";

describe("safeNext", () => {
  it("keeps internal destinations and query strings", () => {
    expect(safeNext("/roadmap?month=2#week-6")).toBe("/roadmap?month=2#week-6");
    expect(safeNext("/whiteboards/board-1")).toBe("/whiteboards/board-1");
  });

  it("rejects external and browser-normalized external destinations", () => {
    for (const raw of [
      null,
      "",
      "https://example.com",
      "//example.com",
      "/\\example.com",
      "/\n/example.com",
      "javascript:alert(1)",
    ]) {
      expect(safeNext(raw)).toBe("/dashboard");
    }
  });
});
