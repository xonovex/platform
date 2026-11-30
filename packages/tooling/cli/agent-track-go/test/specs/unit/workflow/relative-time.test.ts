import {describe, expect, it} from "vitest";
import {
  ageWords,
  clockIn,
  phrase,
  timeOfDayIn,
} from "../../../../internal/workflow/html/assets/js/core/relative-time.js";

const second = 1000;
const minute = 60 * second;
const hour = 60 * minute;
const day = 24 * hour;

describe("the age of an instant", () => {
  const ageOf = ageWords();

  // The words of screen.age of the server, which the script must repeat.
  it.each([
    [30 * second, "less than a minute ago"],
    [minute, "1 minute ago"],
    [59 * minute + 59 * second, "59 minutes ago"],
    [hour, "1 hour ago"],
    [3 * hour, "3 hours ago"],
    [25 * hour, "25 hours ago"],
    [48 * hour, "2 days ago"],
    [1234 * day, "1234 days ago"],
  ])("after %i ms is %s", (elapsed, words) => {
    expect(phrase(ageOf(elapsed))).toBe(words);
  });

  it("has its number apart from its unit", () => {
    expect(ageOf(5 * day)).toMatchObject({count: "5", unit: "days ago"});
    expect(ageOf(hour)).toMatchObject({count: "1", unit: "hour ago"});
  });

  it("has no number below a minute", () => {
    expect(ageOf(0)).toMatchObject({count: "", unit: "less than a minute ago"});
  });

  it("is less than a minute for an instant ahead of the clock", () => {
    expect(ageOf(-5 * second)).toEqual({
      count: "",
      unit: "less than a minute ago",
      lasts: minute + 5 * second,
    });
  });

  it.each([
    ["the first minute", 20 * second, 40 * second],
    ["the next minute", 90 * second, 30 * second],
    ["the first hour", 59 * minute + 59 * second, second],
    ["the next hour", 3 * hour + 10 * minute, 50 * minute],
    ["the first day", 47 * hour + 59 * minute, minute],
    ["the next day", 2 * day + hour, 23 * hour],
    ["a whole unit", 2 * hour, hour],
  ])("lasts until %s", (_, elapsed, lasts) => {
    expect(ageOf(elapsed).lasts).toBe(lasts);
  });
});

describe("the clock of a time zone", () => {
  const winter = Date.UTC(2026, 10, 28, 23, 4, 59);
  const summer = Date.UTC(2026, 5, 28, 0, 4);

  it("writes UTC as the server does", () => {
    expect(clockIn("UTC")(winter)).toBe("2026-11-28 23:04 UTC");
  });

  it("names the offset of the zone at the instant", () => {
    const amsterdam = clockIn("Europe/Amsterdam");
    expect(amsterdam(winter)).toBe("2026-11-29 00:04 UTC+1");
    expect(amsterdam(summer)).toBe("2026-06-28 02:04 UTC+2");
  });

  it("names an offset of part of an hour and one behind UTC", () => {
    expect(clockIn("Asia/Kolkata")(winter)).toBe("2026-11-29 04:34 UTC+5:30");
    expect(clockIn("America/New_York")(winter)).toBe("2026-11-28 18:04 UTC-5");
  });
});

describe("the time of day of an instant", () => {
  const instant = Date.UTC(2026, 10, 28, 13, 2, 40);

  it("has the hour and the minute on the clock of the time zone", () => {
    expect(timeOfDayIn("Europe/Amsterdam")(instant)).toBe("14:02");
    expect(timeOfDayIn("Asia/Kolkata")(instant)).toBe("18:32");
  });

  it("counts the hours of the day from 00", () => {
    expect(timeOfDayIn("UTC")(Date.UTC(2026, 10, 28, 0, 5))).toBe("00:05");
  });
});
