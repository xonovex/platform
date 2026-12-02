import {z} from "zod";

const ToolSchema = z.looseObject({
  directory: z.string().min(1),
  versionPackage: z.string().min(1),
  vendorHash: z.string(),
});

const ToolsSchema = z.record(z.string().min(1), ToolSchema);

/** The Go tools of nix/cli-tools.json, by the name of their Nix package. */
export type Tools = z.infer<typeof ToolsSchema>;

export const parseTools = (text: string, path: string): Tools => {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch (error) {
    throw new Error(`${path} is not valid JSON`, {cause: error});
  }
  const result = ToolsSchema.safeParse(value);
  if (!result.success) {
    throw new Error(`${path}: ${z.prettifyError(result.error)}`);
  }
  return result.data;
};

export const renderTools = (tools: Tools): string =>
  `${JSON.stringify(tools, null, 2)}\n`;

// The tools to refresh: every tool when no name is given, else the named ones.
export const selectTools = (
  tools: Tools,
  names: readonly string[],
): readonly string[] => {
  const known = Object.keys(tools).toSorted();
  if (names.length === 0) return known;
  const unknown = names.filter((name) => !known.includes(name));
  if (unknown.length > 0) {
    throw new Error(
      `Unknown tool ${unknown.join(", ")}. The tools are ${known.join(", ")}.`,
    );
  }
  return names;
};

export const withVendorHash = (
  tools: Tools,
  name: string,
  vendorHash: string,
): Tools => {
  const tool = tools[name];
  if (tool === undefined) throw new Error(`Unknown tool ${name}`);
  return {...tools, [name]: {...tool, vendorHash}};
};

// The hash that a failed fixed-output build of a Go module set reports as the
// one it got, which becomes the tool's vendorHash.
export const vendorHashFromBuildLog = (log: string): string => {
  const hashes = [
    ...log.matchAll(/^\s*got:\s+(sha256-[A-Za-z0-9+/]+=*)\s*$/gm),
  ].map((match) => match[1]);
  const [hash, ...others] = hashes;
  if (hash === undefined || others.length > 0) {
    throw new Error(
      `Expected one "got:" hash in the build log, found ${String(hashes.length)}:\n${log}`,
    );
  }
  return hash;
};
