const REPOSITORY = "drodan/drodan-platform";
const RESERVED_MIRROR_PATHS = new Set([
  "moon.yml",
  "package.json",
  "mirror.json",
]);
const CANONICAL_MESSAGE =
  "is not in canonical form (sorted keys, 2-space indent, LF, final newline)";
const COMMIT_PATTERN = /^[0-9a-f]{40}$/;
const SHA256_PATTERN = /^[0-9a-f]{64}$/;
const PATH_CHARACTERS_PATTERN = /^[\w.@+/-]+$/;

type JsonObject = Readonly<Record<string, unknown>>;

/** One mirrored file: its path in the package, its source path, its hash. */
export interface ManifestRow {
  readonly mirror: string;
  readonly source: string;
  readonly sha256: string;
}

/** The problems found, or the value when there are none. */
export type Checked<T> =
  | {readonly problems: readonly string[]}
  | {readonly problems?: undefined; readonly value: T};

const quote = (value: unknown): string => JSON.stringify(value);

const isObject = (value: unknown): value is JsonObject =>
  typeof value === "object" && value !== null && !Array.isArray(value);

const has = (object: JsonObject, key: string): boolean =>
  Object.hasOwn(object, key);

const matches = (pattern: RegExp, value: unknown): boolean =>
  typeof value === "string" && pattern.test(value);

// A value that failed validation is reported as a problem, so the text it
// stands for is never printed.
const text = (value: unknown): string =>
  typeof value === "string" ? value : "";

const pathProblem = (path: string): string | undefined => {
  if (path.length === 0) return "is empty";
  if (path.startsWith("/")) return "must be relative";
  if (path.endsWith("/")) return "must not end with /";
  if (!PATH_CHARACTERS_PATTERN.test(path)) {
    return "contains a character outside A-Z a-z 0-9 . _ @ + / -";
  }
  const segments = path.split("/");
  if (segments.includes("")) return "contains an empty segment";
  if (segments.some((segment) => segment === "." || segment === "..")) {
    return "contains a . or .. segment";
  }
  return undefined;
};

const mirrorPathProblem = (path: string): string | undefined =>
  pathProblem(path) ??
  (RESERVED_MIRROR_PATHS.has(path)
    ? "is a reserved project file name"
    : undefined);

const unknownKeyProblems = (
  object: JsonObject,
  knownKeys: readonly string[],
  where: string,
): string[] =>
  Object.keys(object)
    .filter((key) => !knownKeys.includes(key))
    .map((key) => `unknown key ${quote(key)} ${where}`);

const sourceProblems = (source: unknown, strict: boolean): string[] => {
  if (!isObject(source)) return ["source is not an object"];
  const problems = strict
    ? unknownKeyProblems(source, ["repository", "commit"], "in source")
    : [];
  if (!has(source, "repository")) {
    problems.push("missing source.repository");
  } else if (source.repository !== REPOSITORY) {
    problems.push(`source.repository must be ${quote(REPOSITORY)}`);
  }
  if (strict) {
    if (!has(source, "commit")) {
      problems.push("missing source.commit");
    } else if (!matches(COMMIT_PATTERN, source.commit)) {
      problems.push("source.commit is not 40 lowercase hex characters");
    }
  }
  return problems;
};

const entryProblems = (
  mirror: string,
  entry: unknown,
  strict: boolean,
): {problems: string[]; row: ManifestRow | undefined} => {
  const label = `files[${quote(mirror)}]`;
  if (!isObject(entry)) {
    return {problems: [`${label} is not an object`], row: undefined};
  }
  const problems = strict
    ? unknownKeyProblems(entry, ["source", "sha256"], `in ${label}`)
    : [];
  if (!has(entry, "source")) {
    problems.push(`missing ${label}.source`);
  } else if (typeof entry.source === "string") {
    const problem = pathProblem(entry.source);
    if (problem !== undefined) {
      problems.push(`${label}.source is not a valid source path: ${problem}`);
    }
  } else {
    problems.push(`${label}.source is not a string`);
  }
  if (strict) {
    if (!has(entry, "sha256")) {
      problems.push(`missing ${label}.sha256`);
    } else if (!matches(SHA256_PATTERN, entry.sha256)) {
      problems.push(`${label}.sha256 is not 64 lowercase hex characters`);
    }
  }
  return {
    problems,
    row: {mirror, source: text(entry.source), sha256: text(entry.sha256)},
  };
};

const filesProblems = (
  files: unknown,
  strict: boolean,
): {problems: string[]; rows: ManifestRow[]} => {
  if (!isObject(files)) return {problems: ["files is not an object"], rows: []};
  const problems: string[] = [];
  const rows: ManifestRow[] = [];
  for (const mirror of Object.keys(files).toSorted()) {
    const problem = mirrorPathProblem(mirror);
    if (problem !== undefined) {
      problems.push(
        `files[${quote(mirror)}] is not a valid mirror path: ${problem}`,
      );
    }
    const entry = entryProblems(mirror, files[mirror], strict);
    problems.push(...entry.problems);
    if (entry.row !== undefined) rows.push(entry.row);
  }
  return {problems, rows};
};

// Strict validation is the check of a committed manifest: it also requires the
// commit and the hashes, and refuses keys it does not know. The list that a
// sync starts from needs only the paths.
const validate = (
  value: unknown,
  strict: boolean,
): {problems: string[]; rows: ManifestRow[]; commit: string} => {
  if (!isObject(value)) {
    return {problems: ["is not a JSON object"], rows: [], commit: ""};
  }
  const commit = isObject(value.source) ? text(value.source.commit) : "";
  const problems = strict
    ? unknownKeyProblems(value, ["source", "files"], "at top level")
    : [];
  if (has(value, "source")) {
    problems.push(...sourceProblems(value.source, strict));
  } else {
    problems.push("missing source");
  }
  if (!has(value, "files")) {
    problems.push("missing files");
    return {problems, rows: [], commit};
  }
  const files = filesProblems(value.files, strict);
  return {problems: [...problems, ...files.problems], rows: files.rows, commit};
};

// Rebuilding in the canonical key order and comparing bytes catches every
// formatting departure at once: unsorted keys, duplicate keys, indentation,
// CRLF and a BOM.
const reorder = (
  object: JsonObject,
  leadingKeys: readonly string[],
  mapValue: (key: string, value: unknown) => unknown = (_key, value) => value,
): JsonObject => {
  const keys = [
    ...leadingKeys.filter((key) => has(object, key)),
    ...Object.keys(object)
      .filter((key) => !leadingKeys.includes(key))
      .toSorted(),
  ];
  return Object.fromEntries(
    keys.map((key) => [key, mapValue(key, object[key])]),
  );
};

const canonicalManifest = (value: JsonObject): JsonObject =>
  reorder(value, ["source", "files"], (key, child) => {
    if (key === "source" && isObject(child)) {
      return reorder(child, ["repository", "commit"]);
    }
    if (key === "files" && isObject(child)) {
      return reorder(child, [], (_mirror, entry) =>
        isObject(entry) ? reorder(entry, ["source", "sha256"]) : entry,
      );
    }
    return child;
  });

export const canonicalText = (value: JsonObject): string =>
  `${JSON.stringify(canonicalManifest(value), null, 2)}\n`;

interface DecodedManifest {
  readonly raw: string;
  readonly value: unknown;
}

/** Decodes manifest bytes as strict UTF-8 JSON; undefined bytes could not be read. */
export const decodeManifest = (
  bytes: Uint8Array | undefined,
  path: string,
): Checked<DecodedManifest> => {
  if (bytes === undefined) return {problems: [`cannot read ${path}`]};
  let raw: string;
  try {
    raw = new TextDecoder("utf-8", {fatal: true, ignoreBOM: true}).decode(
      bytes,
    );
  } catch {
    return {problems: ["is not valid UTF-8"]};
  }
  try {
    return {
      value: {raw, value: JSON.parse(raw.replace(/^\uFEFF/, "")) as unknown},
    };
  } catch {
    return {problems: ["is not valid JSON"]};
  }
};

/**
 * The lines of a valid committed manifest: the source commit, then one
 * `mirror<TAB>source<TAB>sha256` line per file in path order.
 */
export const checkManifest = (
  decoded: DecodedManifest,
): Checked<readonly string[]> => {
  const {problems, rows, commit} = validate(decoded.value, true);
  if (isObject(decoded.value) && decoded.raw !== canonicalText(decoded.value)) {
    problems.push(CANONICAL_MESSAGE);
  }
  if (problems.length > 0) return {problems};
  return {
    value: [
      commit,
      ...rows.map((row) => `${row.mirror}\t${row.source}\t${row.sha256}`),
    ],
  };
};

/** The `mirror<TAB>source` line of each file, from a manifest without hashes. */
export const listManifest = (
  decoded: DecodedManifest,
): Checked<readonly string[]> => {
  const {problems, rows} = validate(decoded.value, false);
  if (problems.length > 0) return {problems};
  return {value: rows.map((row) => `${row.mirror}\t${row.source}`)};
};

const readRows = (input: string): readonly string[] => {
  const body = input.endsWith("\n") ? input.slice(0, -1) : input;
  return body === "" ? [] : body.split("\n");
};

const isTriple = (
  fields: readonly string[],
): fields is readonly [string, string, string] => fields.length === 3;

const rowProblems = (
  line: string,
  number: number,
  seen: Set<string>,
): {problems: string[]; row: ManifestRow | undefined} => {
  const fields = line.split("\t");
  if (!isTriple(fields)) {
    return {
      problems: [
        `row ${String(number)} has ${String(fields.length)} tab-separated fields, expected 3`,
      ],
      row: undefined,
    };
  }
  const [mirror, source, sha256] = fields;
  const problems: string[] = [];
  const mirrorProblem = mirrorPathProblem(mirror);
  if (mirrorProblem !== undefined) {
    problems.push(
      `row ${String(number)} mirror path ${quote(mirror)}: ${mirrorProblem}`,
    );
  }
  if (seen.has(mirror)) {
    problems.push(
      `row ${String(number)} duplicates mirror path ${quote(mirror)}`,
    );
  }
  seen.add(mirror);
  const sourceProblem = pathProblem(source);
  if (sourceProblem !== undefined) {
    problems.push(
      `row ${String(number)} source path ${quote(source)}: ${sourceProblem}`,
    );
  }
  if (!matches(SHA256_PATTERN, sha256)) {
    problems.push(
      `row ${String(number)} sha256 is not 64 lowercase hex characters`,
    );
  }
  return {problems, row: {mirror, source, sha256}};
};

/**
 * The canonical manifest text for the commit and the
 * `mirror<TAB>source<TAB>sha256` rows of the input.
 */
export const manifestText = (
  commit: string,
  input: string,
): Checked<string> => {
  const problems: string[] = [];
  if (!matches(COMMIT_PATTERN, commit)) {
    problems.push("source.commit is not 40 lowercase hex characters");
  }
  const seen = new Set<string>();
  const rows: ManifestRow[] = [];
  for (const [index, line] of readRows(input).entries()) {
    const row = rowProblems(line, index + 1, seen);
    problems.push(...row.problems);
    if (row.row !== undefined) rows.push(row.row);
  }
  if (problems.length > 0) return {problems};
  return {
    value: canonicalText({
      source: {repository: REPOSITORY, commit},
      files: Object.fromEntries(
        rows.map((row) => [
          row.mirror,
          {source: row.source, sha256: row.sha256},
        ]),
      ),
    }),
  };
};
