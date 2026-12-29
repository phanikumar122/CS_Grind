import { describe, expect, it } from "vitest";
import { istDateKey, millisecondsToISTMidnight } from "./calendar";

describe("IST calendar rollover", () => {
  it("rolls to the new year at IST midnight rather than UTC midnight", () => {
    expect(istDateKey(new Date("2027-12-31T18:29:59.999Z"))).toBe("2027-12-31");
    expect(istDateKey(new Date("2027-12-31T18:30:00Z"))).toBe("2028-01-01");
    expect(
      millisecondsToISTMidnight(Date.parse("2027-12-31T18:29:59.999Z")),
    ).toBe(1);
    expect(millisecondsToISTMidnight(Date.parse("2027-12-31T18:30:00Z"))).toBe(
      86_400_000,
    );
  });

  it("keeps February 29 and rolls to March 1 in a leap year", () => {
    expect(istDateKey(new Date("2028-02-28T18:30:00Z"))).toBe("2028-02-29");
    expect(istDateKey(new Date("2028-02-29T18:30:00Z"))).toBe("2028-03-01");
  });
});
