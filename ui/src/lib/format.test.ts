import { describe, expect, it } from "vitest";
import { ago, duration, perWeek } from "./format";

describe("duration", () => {
  it.each([
    [-1, "–"],
    [42, "42s"],
    [252, "4m 12s"],
    [120, "2m"],
    [3 * 3600 + 600, "3h 10m"],
    [2 * 86400, "2d"],
  ])("%ds → %s", (sec, want) => expect(duration(sec)).toBe(want));
});

describe("ago", () => {
  const now = Date.parse("2026-12-06T12:00:00Z");
  it("rounds to the nearest unit", () => {
    expect(ago("2026-12-06T11:59:50Z", now)).toBe("just now");
    expect(ago("2026-12-06T11:30:00Z", now)).toBe("30m ago");
    expect(ago("2026-12-04T12:00:00Z", now)).toBe("2d ago");
  });
});

describe("perWeek", () => {
  it("switches to per day when busy", () => {
    expect(perWeek(3.5)).toBe("3.5/week");
    expect(perWeek(21)).toBe("3/day");
  });
});
