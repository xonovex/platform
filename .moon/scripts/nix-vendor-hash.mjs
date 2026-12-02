// The hash that a failed fixed-output build of a Go module set reports as the
// one it got, which becomes the tool's vendorHash.
export function vendorHashFromBuildLog(log) {
  const hashes = [
    ...log.matchAll(/^\s*got:\s+(sha256-[A-Za-z0-9+/]+=*)\s*$/gm),
  ];
  if (hashes.length !== 1) {
    throw new Error(
      `Expected one "got:" hash in the build log, found ${hashes.length}:\n${log}`,
    );
  }
  return hashes[0][1];
}

// The tools to refresh: every tool when no name is given, else the named ones.
export function selectTools(tools, names) {
  const known = Object.keys(tools).sort();
  if (names.length === 0) return known;
  const unknown = names.filter((name) => !known.includes(name));
  if (unknown.length > 0) {
    throw new Error(
      `Unknown tool ${unknown.join(", ")}. The tools are ${known.join(", ")}.`,
    );
  }
  return names;
}

export function withVendorHash(tools, name, vendorHash) {
  return {...tools, [name]: {...tools[name], vendorHash}};
}
