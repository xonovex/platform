import cliConfig from "@xonovex/eslint-config-cli";

const scripts = "internal/workflow/html/assets";

export default [
  ...cliConfig,
  // The theme script reads its cookie before the first paint, which the
  // Cookie Store API cannot do: it answers later, and only in a secure
  // context. So the script writes the cookie the way it reads it.
  {
    files: [`${scripts}/chrome.js`],
    rules: {"unicorn/no-document-cookie": "off"},
  },
  // The modules of the pages are hexagonal. No global of the browser is
  // declared, so a script names one only through globalThis, and only
  // main.js, the composition root, may do that.
  {
    files: [`${scripts}/js/{core,dom}/**/*.js`],
    rules: {
      "no-restricted-globals": [
        "error",
        {
          name: "globalThis",
          message: "Take it as a port from main.js, the composition root.",
        },
      ],
    },
  },
  // The core is pure: it binds to no page and reads no clock.
  {
    files: [`${scripts}/js/core/**/*.js`],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["**/dom/**", "**/main.js"],
              message: "The core imports only the core.",
            },
          ],
        },
      ],
      "no-restricted-properties": [
        "error",
        {
          object: "Date",
          property: "now",
          message: "Take the instant as a parameter.",
        },
      ],
    },
  },
];
