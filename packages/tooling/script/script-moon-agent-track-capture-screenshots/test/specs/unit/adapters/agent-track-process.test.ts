import {join} from "node:path";
import {PassThrough} from "node:stream";
import {afterEach, describe, expect, it, vi} from "vitest";
import {startAgentTrack} from "../../../../src/adapters/agent-track-process.js";

const mocks = vi.hoisted(() => ({
  execFile: vi.fn(),
  spawn: vi.fn(),
  mkdtemp: vi.fn(() => Promise.resolve("/work")),
  cp: vi.fn(() => Promise.resolve()),
  rm: vi.fn(() => Promise.resolve()),
}));

vi.mock("node:child_process", () => ({
  execFile: mocks.execFile,
  spawn: mocks.spawn,
}));
vi.mock("node:fs/promises", () => ({
  mkdtemp: mocks.mkdtemp,
  cp: mocks.cp,
  rm: mocks.rm,
}));

const options = {
  binary: "/bin/agent-track",
  skills: "/repository/skills",
  source: "/repository/examples/saved-searches",
  bundle: "plans/saved-searches",
  environment: {PATH: "/usr/bin", HOME: "/home/user"},
};

const home = "/work/home";
const env = {
  PATH: "/usr/bin",
  HOME: home,
  XDG_CONFIG_HOME: join(home, "config"),
  XDG_STATE_HOME: join(home, "state"),
  XDG_CACHE_HOME: join(home, "cache"),
  XDG_DATA_HOME: join(home, "data"),
};

// A child process that keeps the exit listener, so a case can end it.
const server = () => {
  const listeners = new Map<string, (code: number) => void>();
  const child = {
    stdout: new PassThrough(),
    kill: vi.fn(),
    once: (event: string, listener: (code: number) => void) => {
      listeners.set(event, listener);
      return child;
    },
    exit: (code: number) => {
      listeners.get("exit")?.(code);
    },
  };
  mocks.spawn.mockReturnValue(child);
  return child;
};

afterEach(() => {
  vi.clearAllMocks();
});

describe("startAgentTrack", () => {
  type Callback = (error: Error | null, stdout: string) => void;

  it("copies the bundle into a directory of its own", async () => {
    await startAgentTrack(options);

    expect(mocks.mkdtemp).toHaveBeenCalledWith(
      expect.stringContaining("agent-track-screenshots-"),
    );
    expect(mocks.cp).toHaveBeenCalledWith(
      options.source,
      "/work/plans/saved-searches",
      {recursive: true},
    );
  });

  it("runs status with the schemas of the checkout and a home of its own", async () => {
    mocks.execFile.mockImplementation(
      (_file: string, _args: string[], _options: unknown, done: Callback) => {
        done(null, "plans/saved-searches: Saved searches\n");
      },
    );
    const agentTrack = await startAgentTrack(options);

    await expect(agentTrack.status()).resolves.toBe(
      "plans/saved-searches: Saved searches\n",
    );
    expect(mocks.execFile).toHaveBeenCalledWith(
      "/bin/agent-track",
      ["status", "--skills", "/repository/skills", "plans/saved-searches"],
      {cwd: "/work", env},
      expect.any(Function),
    );
  });

  it("rejects when status fails", async () => {
    mocks.execFile.mockImplementation(
      (_file: string, _args: string[], _options: unknown, done: Callback) => {
        done(new Error("exit status 1"), "");
      },
    );
    const agentTrack = await startAgentTrack(options);

    await expect(agentTrack.status()).rejects.toThrow("exit status 1");
  });

  it("returns the first line that serve prints", async () => {
    const child = server();
    const agentTrack = await startAgentTrack(options);

    const url = agentTrack.serve();
    child.stdout.write("http://127.0.0.1:4100/?token=secret \n");

    await expect(url).resolves.toBe("http://127.0.0.1:4100/?token=secret");
    expect(mocks.spawn).toHaveBeenCalledWith(
      "/bin/agent-track",
      ["serve", "--skills", "/repository/skills", "plans/saved-searches"],
      {cwd: "/work", env, stdio: ["ignore", "pipe", "inherit"]},
    );
  });

  it("rejects when serve ends before it prints its URL", async () => {
    const child = server();
    const agentTrack = await startAgentTrack(options);

    const url = agentTrack.serve();
    child.exit(2);

    await expect(url).rejects.toThrow(
      "agent-track serve ended with 2 before it printed its URL",
    );
  });

  it("stops every server and removes its directory on close", async () => {
    const child = server();
    const agentTrack = await startAgentTrack(options);
    const url = agentTrack.serve();
    child.stdout.write("http://127.0.0.1:4100/\n");
    await url;

    await agentTrack.close();

    expect(child.kill).toHaveBeenCalledWith("SIGINT");
    expect(mocks.rm).toHaveBeenCalledWith("/work", {
      recursive: true,
      force: true,
    });
  });
});
