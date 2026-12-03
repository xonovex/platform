/** The text of a terminal window, and the design-system files that draw it. */
export interface TerminalWindow {
  readonly command: string;
  readonly output: string;
  /** The text of tokens.css of the design system. */
  readonly tokens: string;
  readonly regularFont: Uint8Array;
  readonly boldFont: Uint8Array;
}

/** The element of the terminal page that the image shows. */
export const windowSelector = ".window";

const escapeHtml = (text: string): string =>
  text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

// The page embeds the font, so the image shows the same glyphs on every
// machine, whatever fonts it has.
const fontFace = (weight: number, font: Uint8Array): string =>
  `@font-face { font-family: "JetBrains Mono NL"; font-weight: ${String(weight)}; src: url("data:font/ttf;base64,${Buffer.from(font).toString("base64")}") format("truetype"); }`;

const style = `
body { margin: 0; background: transparent; }
.window { display: inline-block; overflow: hidden; background: var(--canvas); border: 1px solid var(--border); border-radius: 10px; }
.bar { display: flex; gap: 8px; align-items: center; height: 36px; padding: 0 14px; background: var(--surface); border-bottom: 1px solid var(--border); }
.dot { width: 12px; height: 12px; background: var(--border); border-radius: 50%; }
pre { margin: 0; padding: 18px 22px 22px; color: var(--secondary); font: 14px/1.6 var(--font-mono); }
.prompt { color: var(--green); }
.command { color: var(--text); font-weight: 700; }
`;

/**
 * An HTML document that shows the command and its output in a dark terminal
 * window, in the colours and the monospace font of the design system.
 */
export const terminalPage = (window: TerminalWindow): string =>
  [
    '<!doctype html><html lang="en" data-theme="dark"><head><meta charset="utf-8"><style>',
    window.tokens,
    fontFace(400, window.regularFont),
    fontFace(700, window.boldFont),
    style,
    '</style></head><body><div class="window"><div class="bar"><span class="dot"></span><span class="dot"></span><span class="dot"></span></div>',
    `<pre><span class="prompt">$</span> <span class="command">${escapeHtml(window.command)}</span>`,
    escapeHtml(window.output.trimEnd()),
    '<span class="prompt">$</span></pre></div></body></html>',
  ].join("\n");
