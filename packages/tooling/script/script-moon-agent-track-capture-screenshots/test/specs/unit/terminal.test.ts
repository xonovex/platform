import {describe, expect, it} from "vitest";
import {terminalPage, windowSelector} from "../../../src/terminal.js";

const page = terminalPage({
  command: "agent-track status plans/<change>",
  output: "a & b\n<c>\n\n",
  tokens: ":root { --canvas: #ffffff; }",
  regularFont: new Uint8Array([1, 2, 3]),
  boldFont: new Uint8Array([4, 5]),
});

describe("terminalPage", () => {
  it("shows the escaped command and output between two prompts", () => {
    expect(page).toContain(
      '<span class="prompt">$</span> <span class="command">agent-track status plans/&lt;change&gt;</span>\na &amp; b\n&lt;c&gt;\n<span class="prompt">$</span></pre>',
    );
  });

  it("embeds the tokens and both weights of the font", () => {
    expect(page).toContain(":root { --canvas: #ffffff; }");
    expect(page).toContain(
      'font-weight: 400; src: url("data:font/ttf;base64,AQID")',
    );
    expect(page).toContain(
      'font-weight: 700; src: url("data:font/ttf;base64,BAU=")',
    );
  });

  it("draws the window that the selector names in the dark theme", () => {
    expect(page).toContain('<html lang="en" data-theme="dark">');
    expect(page).toContain('<div class="window">');
    expect(windowSelector).toBe(".window");
  });
});
