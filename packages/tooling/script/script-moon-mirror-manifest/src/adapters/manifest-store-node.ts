import {readFileSync, renameSync, rmSync, writeFileSync} from "node:fs";
import {basename, dirname, join} from "node:path";
import type {ManifestStore} from "../mirror-manifest.js";

/**
 * Reads a manifest from disk, and replaces it through a temporary file in the
 * same directory and a rename.
 */
export const nodeManifestStore = (processId: number): ManifestStore => ({
  read: (path) => {
    try {
      return readFileSync(path);
    } catch {
      return;
    }
  },
  replace: (path, text) => {
    const temporary = join(
      dirname(path),
      `.${basename(path)}.${String(processId)}.tmp`,
    );
    try {
      writeFileSync(temporary, text);
      renameSync(temporary, path);
    } catch (error) {
      rmSync(temporary, {force: true});
      throw error;
    }
  },
});
