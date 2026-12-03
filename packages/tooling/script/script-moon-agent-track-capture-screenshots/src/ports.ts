/** The agent-track binary, run on the example bundle. */
export interface AgentTrack {
  /** Runs agent-track status and returns what it printed. */
  readonly status: () => Promise<string>;
  /** Starts agent-track serve and returns the URL it printed, with its token. */
  readonly serve: () => Promise<string>;
}

/** A page of a site to photograph, and the absolute path of its image. */
export interface SiteShot {
  readonly url: string;
  readonly file: string;
  readonly fullPage: boolean;
}

/** A browser that writes PNG images. */
export interface Camera {
  /**
   * Photographs the element that matches selector in the HTML document, with
   * a transparent background around it.
   */
  readonly photographHtml: (
    html: string,
    selector: string,
    file: string,
  ) => Promise<void>;
  /**
   * Opens entry, which grants the session, then photographs each page once
   * it is ready and nothing on it moves.
   */
  readonly photographSite: (
    entry: string,
    shots: readonly SiteShot[],
  ) => Promise<void>;
}

/** The running binary and browser of one capture, and how to stop both. */
export interface Session {
  readonly agentTrack: AgentTrack;
  readonly camera: Camera;
  readonly close: () => Promise<void>;
}
