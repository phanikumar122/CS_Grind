import { describe, expect, it } from "vitest";
import { countdownParts, isLaunchLocked, LAUNCH_AT } from "./launch";

describe("launch lock", () => {
  it("unlocks exactly at January 1 midnight IST", () => {
    expect(LAUNCH_AT).toBe(Date.parse("2026-12-31T18:30:00Z"));
    expect(isLaunchLocked(LAUNCH_AT - 1)).toBe(true);
    expect(isLaunchLocked(LAUNCH_AT)).toBe(false);
    expect(isLaunchLocked(LAUNCH_AT + 365 * 86400000)).toBe(false);
  });

  it("splits remaining time into days, hours, minutes, and seconds", () => {
    const remaining = (86400 + 2 * 3600 + 3 * 60 + 4) * 1000;
    expect(
      countdownParts(LAUNCH_AT - remaining).map((part) => part.value),
    ).toEqual([1, 2, 3, 4]);
  });

  it("rounds the final partial second up and never counts below zero", () => {
    expect(countdownParts(LAUNCH_AT - 1).map((part) => part.value)).toEqual([
      0, 0, 0, 1,
    ]);
    expect(countdownParts(LAUNCH_AT).map((part) => part.value)).toEqual([
      0, 0, 0, 0,
    ]);
    expect(countdownParts(LAUNCH_AT + 1000).map((part) => part.value)).toEqual([
      0, 0, 0, 0,
    ]);
  });
});
