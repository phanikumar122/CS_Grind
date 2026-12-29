import { describe, expect, it } from "vitest";
import {
  difficultyLabel,
  formatFullDate,
  formatMediumDate,
  formatShortDate,
  formatTimestamp,
  initials,
  percentLabel,
  pluralize,
  trackLabel,
} from "./format";

describe("IST date formatting", () => {
  it("formats civil dates without timezone drift", () => {
    expect(formatFullDate("2027-03-14")).toContain("Sunday");
    expect(formatFullDate("2027-03-14")).toContain("14 March 2027");
    expect(formatMediumDate("2027-03-14")).toContain("Sun");
    expect(formatMediumDate("2027-03-14")).toContain("14 Mar");
    expect(formatMediumDate("2027-03-14")).toContain("2027");
    expect(formatShortDate("2027-03-14")).toContain("14 Mar");
    expect(formatShortDate("2027-03-14")).toContain("2027");
  });

  it("formats instants in Asia/Kolkata", () => {
    // 04:30 UTC is 10:00 IST.
    const formatted = formatTimestamp("2027-03-14T04:30:00Z");
    expect(formatted).toContain("14 Mar");
    expect(formatted).toContain("2027");
    expect(formatted).toContain("10:00");
  });
});

describe("label helpers", () => {
  it("formats percentages to at most one decimal", () => {
    expect(percentLabel(0)).toBe("0%");
    expect(percentLabel(20)).toBe("20%");
    expect(percentLabel(0.2739)).toBe("0.3%");
    expect(percentLabel(100)).toBe("100%");
  });

  it("maps track, difficulty, initials, and plurals", () => {
    expect(trackLabel("DSA")).toBe("DSA");
    expect(trackLabel("CORE_CS")).toBe("Core CS");
    expect(difficultyLabel("EASY")).toBe("Easy");
    expect(difficultyLabel("MEDIUM")).toBe("Medium");
    expect(difficultyLabel("HARD")).toBe("Hard");
    expect(initials("Asha Rao")).toBe("AR");
    expect(initials("phani")).toBe("PH");
    expect(initials("  ")).toBe("?");
    expect(pluralize(1, "day")).toBe("day");
    expect(pluralize(0, "day")).toBe("days");
    expect(pluralize(2, "entry", "entries")).toBe("entries");
  });
});
