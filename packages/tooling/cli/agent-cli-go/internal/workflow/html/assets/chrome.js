// Applies the mode that the person chose and keeps the choice. The page loads
// this script before its body, so the first paint has the chosen mode. The
// choice is a cookie because the server takes a new port on every start: the
// storage of a page belongs to one port, a cookie of the host to all of them.
// Without a choice the page follows the system appearance. The page loads
// this file as a classic script, so the block keeps its names out of the
// global scope.
{
  const {document} = globalThis;
  const name = "xonovex-theme";
  const root = document.documentElement;
  const system = globalThis.matchMedia("(prefers-color-scheme: dark)");
  const stored = document.cookie
    .split("; ")
    .find((cookie) => cookie.startsWith(name + "="))
    ?.slice(name.length + 1);
  if (stored === "light" || stored === "dark") {
    root.dataset.theme = stored;
  }
  const active = () =>
    root.dataset.theme ?? (system.matches ? "dark" : "light");

  document.addEventListener("DOMContentLoaded", () => {
    const button = document.querySelector("[data-mode-switch]");
    if (!button) {
      return;
    }
    // The name stays "Dark mode"; aria-pressed says whether it is on.
    const show = () =>
      button.setAttribute("aria-pressed", String(active() === "dark"));
    show();
    system.addEventListener("change", show);
    button.addEventListener("click", () => {
      const next = active() === "dark" ? "light" : "dark";
      root.dataset.theme = next;
      document.cookie = `${name}=${next}; path=/; max-age=31536000; SameSite=Strict`;
      show();
    });
  });
}
