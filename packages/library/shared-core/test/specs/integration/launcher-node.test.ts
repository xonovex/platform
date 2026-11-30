import {spawn} from "node:child_process";
import {once} from "node:events";
import {expect, test} from "vitest";

const adapter = new URL("../../../dist/src/launcher-node.js", import.meta.url);

test
  .skipIf(process.platform === "win32")
  .each(["SIGINT", "SIGTERM", "SIGHUP"] as const)(
  "forwards %s sent only to the wrapper",
  async (signal) => {
    const wrapper = spawn(
      process.execPath,
      [
        "--input-type=module",
        "-e",
        `
          const {createNodeRuntime} = await import(${JSON.stringify(adapter.href)});
          const runtime = createNodeRuntime(import.meta.url);
          const count = process.listenerCount(${JSON.stringify(signal)});
          const outcome = await runtime.runBinary(
            process.execPath,
            ["-e", "console.log('ready'); setTimeout(() => process.exit(99), 3000)"],
            process.env,
          );
          console.log(JSON.stringify({outcome, listeners: process.listenerCount(${JSON.stringify(signal)}) - count}));
        `,
      ],
      {stdio: ["ignore", "pipe", "inherit"]},
    );
    let output = "";
    wrapper.stdout.setEncoding("utf8");
    wrapper.stdout.on("data", (chunk: string) => {
      const ready = output.includes("ready\n");
      output += chunk;
      if (!ready && output.includes("ready\n")) wrapper.kill(signal);
    });

    expect(await once(wrapper, "close")).toEqual([0, null]);
    expect(output.trim().split("\n")).toEqual([
      "ready",
      JSON.stringify({
        outcome: {kind: "closed", code: null, signal},
        listeners: 0,
      }),
    ]);
  },
);
