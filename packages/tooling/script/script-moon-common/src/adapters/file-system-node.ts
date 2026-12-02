import {
  accessSync,
  constants,
  cpSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  renameSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import {basename, dirname, join} from "node:path";
import type {FileSystem} from "../file-system.js";

/**
 * The adapter that reaches the real disk. It is the one implementation the unit
 * tier cannot drive, so test/specs/integration/adapters/file-system-node.test.ts
 * covers it.
 */
export const nodeFileSystem: FileSystem = {
  readText: (path) => readFileSync(path, "utf8"),
  readBytes: (path) => readFileSync(path),
  readDirectory: (path) => readdirSync(path),
  isFile: (path) => {
    try {
      return statSync(path).isFile();
    } catch {
      return false;
    }
  },
  isDirectory: (path) => {
    try {
      return statSync(path).isDirectory();
    } catch {
      return false;
    }
  },
  isExecutableFile: (path) => {
    try {
      accessSync(path, constants.X_OK);
      return statSync(path).isFile();
    } catch {
      return false;
    }
  },
  writeFile: (path, text) => {
    mkdirSync(dirname(path), {recursive: true});
    writeFileSync(path, text, "utf8");
  },
  // A rename within one directory is atomic, so the text goes to a temporary
  // file beside the target first.
  replaceFile: (path, text) => {
    const temporary = join(
      dirname(path),
      `.${basename(path)}.${String(process.pid)}.tmp`,
    );
    try {
      writeFileSync(temporary, text, "utf8");
      renameSync(temporary, path);
    } catch (error) {
      rmSync(temporary, {force: true});
      throw error;
    }
  },
  makeDirectory: (path) => {
    mkdirSync(path, {recursive: true});
  },
  copyDirectory: (source, target) => {
    cpSync(source, target, {recursive: true});
  },
};
