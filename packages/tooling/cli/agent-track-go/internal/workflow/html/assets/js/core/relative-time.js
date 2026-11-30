// The words of an instant: its age in the words of the server, and its time
// on the clock of a time zone in the form of the server.

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

/**
 * The age of an instant as the server writes it: "5" and "days ago". An age
 * of less than a minute has no count.
 * @typedef {object} Age
 * @property {string} count The number, empty when the age has none.
 * @property {string} unit The words after the number.
 * @property {number} lasts The milliseconds until the age has other words.
 */

/**
 * Returns the age of an instant from the milliseconds since it, in the
 * largest whole unit: minutes below an hour, hours below two days, then days.
 * @returns {(elapsed: number) => Age}
 */
export function ageWords() {
  const format = new Intl.RelativeTimeFormat("en", {numeric: "always"});
  return (elapsed) => {
    if (elapsed < minute) {
      return {
        count: "",
        unit: "less than a minute ago",
        lasts: minute - elapsed,
      };
    }
    const {size, name} = unitOf(elapsed);
    const count = Math.floor(elapsed / size);
    const unit = format
      .formatToParts(-count, name)
      .filter((part) => part.type === "literal")
      .map((part) => part.value)
      .join("")
      .trim();
    return {count: String(count), unit, lasts: size - (elapsed % size)};
  };
}

/**
 * @param {number} elapsed
 * @returns {{size: number, name: "minute" | "hour" | "day"}}
 */
function unitOf(elapsed) {
  if (elapsed < hour) {
    return {size: minute, name: "minute"};
  }
  if (elapsed < 2 * day) {
    return {size: hour, name: "hour"};
  }
  return {size: day, name: "day"};
}

/**
 * The age in one phrase, as "5 days ago".
 * @param {Age} age
 * @returns {string}
 */
export function phrase(age) {
  return age.count === "" ? age.unit : age.count + " " + age.unit;
}

/** @typedef {"year" | "month" | "day" | "hour" | "minute" | "timeZoneName"} ClockPart */

/**
 * Returns the time of an instant on the clock of the time zone with the
 * offset of the zone from UTC, as "2026-11-28 16:04 UTC+1".
 * @param {string} timeZone
 * @returns {(instant: number) => string}
 */
export function clockIn(timeZone) {
  const format = new Intl.DateTimeFormat("en", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZoneName: "shortOffset",
  });
  return (instant) => {
    // The format asks for each of these parts, so each one is there.
    const part = /** @type {Record<ClockPart, string>} */ (
      Object.fromEntries(
        format.formatToParts(instant).map(({type, value}) => [type, value]),
      )
    );
    const zone = part.timeZoneName.replace(/^GMT(?:\+0$)?/, "UTC");
    return `${part.year}-${part.month}-${part.day} ${part.hour}:${part.minute} ${zone}`;
  };
}

/**
 * Returns the time of day of an instant on the clock of the time zone, as
 * "16:04".
 * @param {string} timeZone
 * @returns {(instant: number) => string}
 */
export function timeOfDayIn(timeZone) {
  const format = new Intl.DateTimeFormat("en", {
    timeZone,
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  return (instant) => format.format(instant);
}
