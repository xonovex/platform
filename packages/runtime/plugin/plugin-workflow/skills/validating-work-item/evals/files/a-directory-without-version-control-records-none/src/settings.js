import {readFileSync} from "node:fs";

export const loadSettings = () =>
  JSON.parse(
    readFileSync(new URL("../settings.json", import.meta.url), "utf8"),
  );
