import {loadSettings} from "./settings.js";

const {retryLimit} = loadSettings();

export const retry = (attempts) => attempts < retryLimit;
