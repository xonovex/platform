import type {PackageJson} from "@xonovex/script-moon-common/package-json";
import {describe, expect, it} from "vitest";
import {
  parseLockstepNames,
  planLockstep,
  type WorkspacePackage,
} from "../../../src/lockstep.js";

// Every package of these fixtures counts as released unless a case says not.
const always = (): boolean => true;

const workspacePackage = (
  directory: string,
  pkg: PackageJson,
  headVersion = pkg.version,
): WorkspacePackage => ({
  path: `/repo/packages/${directory}/package.json`,
  pkg,
  headVersion,
});

// eslint-config-base devDepends on prettier-config while prettier-config
// depends on eslint-config-base, so neither can be bumped first.
const cyclicLine = (): readonly WorkspacePackage[] => [
  workspacePackage("eslint-config-base", {
    name: "@xonovex/eslint-config-base",
    version: "0.1.22",
    devDependencies: {"@xonovex/prettier-config": "0.1.22"},
  }),
  workspacePackage("prettier-config", {
    name: "@xonovex/prettier-config",
    version: "0.1.22",
    dependencies: {"@xonovex/eslint-config-base": "0.1.22"},
  }),
];

describe("parseLockstepNames", () => {
  it("splits, trims and keeps the requested order", () => {
    expect(parseLockstepNames(" a , b,c ")).toEqual(["a", "b", "c"]);
  });

  it("rejects an empty set", () => {
    expect(() => parseLockstepNames(" , ")).toThrow(
      "needs at least one package name",
    );
  });

  it("rejects a repeated package", () => {
    expect(() => parseLockstepNames("a,b,a")).toThrow(
      "duplicate lockstep package a",
    );
  });
});

describe("planLockstep", () => {
  it("moves a dependency cycle to one version in a single plan", () => {
    const plan = planLockstep({
      packages: cyclicLine(),
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.targetVersion).toBe("0.2.0");
    expect(plan.members.map((member) => member.pkg.version)).toEqual([
      "0.2.0",
      "0.2.0",
    ]);
    expect(
      plan.members[0]?.pkg.devDependencies?.["@xonovex/prettier-config"],
    ).toBe("0.2.0");
    expect(
      plan.members[1]?.pkg.dependencies?.["@xonovex/eslint-config-base"],
    ).toBe("0.2.0");
    expect(plan.dependents).toEqual([]);
  });

  it("resolves a member by its project directory", () => {
    const plan = planLockstep({
      packages: cyclicLine(),
      names: ["eslint-config-base", "prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.members.map((member) => member.name)).toEqual([
      "@xonovex/eslint-config-base",
      "@xonovex/prettier-config",
    ]);
  });

  it("lifts a member a peer already patch-bumped to the shared version", () => {
    const packages = [
      workspacePackage(
        "eslint-config-base",
        {
          name: "@xonovex/eslint-config-base",
          version: "0.1.23",
          devDependencies: {"@xonovex/prettier-config": "0.1.22"},
        },
        "0.1.22",
      ),
      ...cyclicLine().slice(1),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.baseVersion).toBe("0.1.22");
    expect(plan.targetVersion).toBe("0.2.0");
    expect(plan.members[0]?.previousVersion).toBe("0.1.23");
    expect(plan.members[0]?.pkg.version).toBe("0.2.0");
    expect(plan.members[0]?.baseVersion).toBe("0.1.22");
  });

  it("moves optionalDependencies of an out-of-set consumer", () => {
    const packages = [
      workspacePackage("agent-launch-go", {
        name: "@xonovex/agent-launch-go",
        version: "0.1.31",
        optionalDependencies: {
          "@xonovex/agent-launch-go-linux-x64": "0.1.31",
          "@xonovex/agent-launch-go-win32-x64": "0.1.31",
        },
      }),
      workspacePackage("agent-launch-go-linux-x64", {
        name: "@xonovex/agent-launch-go-linux-x64",
        version: "0.1.31",
      }),
      workspacePackage("agent-launch-go-win32-x64", {
        name: "@xonovex/agent-launch-go-win32-x64",
        version: "0.1.31",
      }),
      workspacePackage("agent-launch-go-github", {
        name: "@xonovex/agent-launch-go-github",
        version: "0.0.0",
        private: true,
        optionalDependencies: {"@xonovex/agent-launch-go-linux-x64": "0.1.31"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: [
        "@xonovex/agent-launch-go",
        "@xonovex/agent-launch-go-linux-x64",
        "@xonovex/agent-launch-go-win32-x64",
      ],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.members[0]?.pkg.optionalDependencies).toEqual({
      "@xonovex/agent-launch-go-linux-x64": "0.2.0",
      "@xonovex/agent-launch-go-win32-x64": "0.2.0",
    });
    expect(plan.dependents).toHaveLength(1);
    expect(plan.dependents[0]?.name).toBe("@xonovex/agent-launch-go-github");
    expect(plan.dependents[0]?.newVersion).toBeUndefined();
    expect(
      plan.dependents[0]?.pkg.optionalDependencies?.[
        "@xonovex/agent-launch-go-linux-x64"
      ],
    ).toBe("0.2.0");
  });

  it("patch-bumps an unbumped public dependent once for the whole set", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("agent-launch-go", {
        name: "@xonovex/agent-launch-go",
        version: "0.1.31",
        devDependencies: {
          "@xonovex/eslint-config-base": "0.1.22",
          "@xonovex/prettier-config": "0.1.22",
        },
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.dependents).toHaveLength(1);
    expect(plan.dependents[0]?.referenceCount).toBe(2);
    expect(plan.dependents[0]?.previousVersion).toBe("0.1.31");
    expect(plan.dependents[0]?.newVersion).toBe("0.1.32");
  });

  it("propagates a patch-bumped dependent along the whole chain", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("mid", {
        name: "@xonovex/mid",
        version: "1.4.0",
        devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
      }),
      workspacePackage("outer", {
        name: "@xonovex/outer",
        version: "3.0.0",
        dependencies: {"@xonovex/mid": "1.4.0"},
      }),
      workspacePackage("leaf", {
        name: "@xonovex/leaf",
        version: "5.2.9",
        dependencies: {"@xonovex/outer": "3.0.0"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    const byName = new Map(
      plan.dependents.map((dependent) => [dependent.name, dependent]),
    );
    expect(byName.get("@xonovex/mid")?.newVersion).toBe("1.4.1");
    expect(byName.get("@xonovex/outer")?.newVersion).toBe("3.0.1");
    expect(byName.get("@xonovex/outer")?.pkg.dependencies).toEqual({
      "@xonovex/mid": "1.4.1",
    });
    expect(byName.get("@xonovex/leaf")?.newVersion).toBe("5.2.10");
    expect(byName.get("@xonovex/leaf")?.pkg.dependencies).toEqual({
      "@xonovex/outer": "3.0.1",
    });
  });

  it("stops propagation at a dependent that keeps its version", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("internal", {
        name: "@xonovex/internal",
        version: "0.0.0",
        private: true,
        devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
      }),
      workspacePackage("beyond", {
        name: "@xonovex/beyond",
        version: "3.0.0",
        dependencies: {"@xonovex/internal": "0.0.0"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.dependents.map((dependent) => dependent.name)).toEqual([
      "@xonovex/internal",
    ]);
    expect(plan.dependents[0]?.newVersion).toBeUndefined();
  });

  it("moves a member reference to a patch-bumped dependent", () => {
    const packages = [
      workspacePackage("eslint-config-base", {
        name: "@xonovex/eslint-config-base",
        version: "0.1.22",
        devDependencies: {"@xonovex/tooling": "1.4.0"},
      }),
      workspacePackage("tooling", {
        name: "@xonovex/tooling",
        version: "1.4.0",
        dependencies: {"@xonovex/eslint-config-base": "0.1.22"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.dependents[0]?.newVersion).toBe("1.4.1");
    expect(plan.members[0]?.pkg.devDependencies).toEqual({
      "@xonovex/tooling": "1.4.1",
    });
  });

  it("leaves an already bumped dependent version alone", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage(
        "agent-launch-go",
        {
          name: "@xonovex/agent-launch-go",
          version: "0.1.32",
          devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
        },
        "0.1.31",
      ),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.dependents[0]?.newVersion).toBeUndefined();
    expect(
      plan.dependents[0]?.pkg.devDependencies?.["@xonovex/eslint-config-base"],
    ).toBe("0.2.0");
  });

  it("rewrites references held by a package with no name or no version", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("nameless", {
        dependencies: {"@xonovex/eslint-config-base": "0.1.22"},
      }),
      workspacePackage("versionless", {
        name: "@xonovex/versionless",
        dependencies: {"@xonovex/prettier-config": "0.1.22"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    const nameless = plan.dependents.find((dependent) =>
      dependent.path.includes("nameless"),
    );
    expect(nameless?.name).toBe("/repo/packages/nameless/package.json");
    expect(nameless?.newVersion).toBeUndefined();
    expect(nameless?.pkg.dependencies).toEqual({
      "@xonovex/eslint-config-base": "0.2.0",
    });

    const versionless = plan.dependents.find(
      (dependent) => dependent.name === "@xonovex/versionless",
    );
    expect(versionless?.newVersion).toBeUndefined();
    expect(versionless?.pkg.dependencies).toEqual({
      "@xonovex/prettier-config": "0.2.0",
    });
  });

  it("ignores a package whose references already hold the target", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("agent-launch-go", {
        name: "@xonovex/agent-launch-go",
        version: "0.1.31",
        devDependencies: {"@xonovex/eslint-config-base": "0.2.0"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.dependents).toEqual([]);
  });

  it("accepts an exact target version and a prerelease identifier", () => {
    const packages = cyclicLine();
    const names = ["@xonovex/eslint-config-base", "@xonovex/prettier-config"];

    expect(
      planLockstep({
        packages,
        names,
        bumpType: "patch",
        preid: undefined,
        exact: "1.0.0",
        isReleased: always,
      }).targetVersion,
    ).toBe("1.0.0");
    expect(
      planLockstep({
        packages,
        names,
        bumpType: "minor",
        preid: "beta",
        exact: undefined,
        isReleased: always,
      }).targetVersion,
    ).toBe("0.2.0-beta.0");
  });

  it("rejects an empty set", () => {
    expect(() =>
      planLockstep({
        packages: cyclicLine(),
        names: [],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow("needs at least one package");
  });

  it("rejects an unknown, ambiguous or incomplete member", () => {
    const packages = cyclicLine();
    expect(() =>
      planLockstep({
        packages,
        names: ["@xonovex/missing"],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow("unknown lockstep package @xonovex/missing");

    expect(() =>
      planLockstep({
        packages: [...packages, ...packages],
        names: ["@xonovex/prettier-config"],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow("ambiguous lockstep package @xonovex/prettier-config");

    expect(() =>
      planLockstep({
        packages: [workspacePackage("broken", {name: "@xonovex/broken"})],
        names: ["@xonovex/broken"],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow("missing a name or version");
  });

  it("keeps a never-released dependent at its version and moves its exact reference", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("launcher", {
        name: "@xonovex/launcher",
        version: "0.1.0",
        devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
        optionalDependencies: {"@xonovex/launcher-linux-x64": "0.1.0"},
      }),
      workspacePackage("launcher-linux-x64", {
        name: "@xonovex/launcher-linux-x64",
        version: "0.1.0",
      }),
      workspacePackage("released", {
        name: "@xonovex/released",
        version: "2.3.0",
        devDependencies: {"@xonovex/prettier-config": "0.1.22"},
      }),
    ];
    const asked: string[] = [];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "patch",
      preid: undefined,
      exact: undefined,
      isReleased: (path, version) => {
        asked.push(`${path}@${version}`);
        return !path.includes("launcher");
      },
    });

    const byName = new Map(
      plan.dependents.map((dependent) => [dependent.name, dependent]),
    );
    const launcher = byName.get("@xonovex/launcher");
    expect(launcher?.newVersion).toBeUndefined();
    expect(launcher?.previousVersion).toBeUndefined();
    expect(launcher?.pkg).toEqual({
      name: "@xonovex/launcher",
      version: "0.1.0",
      devDependencies: {"@xonovex/eslint-config-base": "0.1.23"},
      optionalDependencies: {"@xonovex/launcher-linux-x64": "0.1.0"},
    });
    expect(launcher?.referenceCount).toBe(1);
    expect(byName.get("@xonovex/released")?.newVersion).toBe("2.3.1");
    expect(byName.has("@xonovex/launcher-linux-x64")).toBe(false);
    expect(asked).toContain("/repo/packages/launcher/package.json@0.1.0");
    expect(asked).toContain("/repo/packages/released/package.json@2.3.0");
  });

  it("moves members that reference each other with the line, released or not", () => {
    const asked: string[] = [];

    const plan = planLockstep({
      packages: cyclicLine(),
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "patch",
      preid: undefined,
      exact: undefined,
      isReleased: (path) => {
        asked.push(path);
        return false;
      },
    });

    expect(asked).toEqual([]);
    expect(plan.members.map((member) => member.pkg.version)).toEqual([
      "0.1.23",
      "0.1.23",
    ]);
    expect(plan.dependents).toEqual([]);
  });

  it("ends propagation at a never-released dependent", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("fresh", {
        name: "@xonovex/fresh",
        version: "0.1.0",
        devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
      }),
      workspacePackage("holder", {
        name: "@xonovex/holder",
        version: "1.0.0",
        dependencies: {"@xonovex/fresh": "0.1.0"},
      }),
    ];

    const plan = planLockstep({
      packages,
      names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
      bumpType: "patch",
      preid: undefined,
      exact: undefined,
      isReleased: (path) => !path.includes("fresh"),
    });

    expect(plan.dependents.map((dependent) => dependent.name)).toEqual([
      "@xonovex/fresh",
    ]);
    expect(plan.dependents[0]?.newVersion).toBeUndefined();
  });
});

// A launcher pins its two platform packages at its own version, and a private
// release package pins the platform packages only. The package named by holder
// holds an exact reference to a member of the config line.
const cliLine = (
  version = "0.3.0",
  holder: "cli" | "cli-linux-x64" = "cli",
): readonly WorkspacePackage[] => [
  workspacePackage("cli", {
    name: "@xonovex/cli",
    version,
    ...(holder === "cli"
      ? {devDependencies: {"@xonovex/eslint-config-base": "0.1.22"}}
      : {}),
    optionalDependencies: {
      "@xonovex/cli-linux-x64": version,
      "@xonovex/cli-win32-x64": version,
    },
  }),
  workspacePackage("cli-linux-x64", {
    name: "@xonovex/cli-linux-x64",
    version,
    ...(holder === "cli-linux-x64"
      ? {devDependencies: {"@xonovex/prettier-config": "0.1.22"}}
      : {}),
  }),
  workspacePackage("cli-win32-x64", {name: "@xonovex/cli-win32-x64", version}),
  workspacePackage("cli-github", {
    name: "@xonovex/cli-github",
    version: "0.0.0",
    private: true,
    optionalDependencies: {
      "@xonovex/cli-linux-x64": version,
      "@xonovex/cli-win32-x64": version,
    },
  }),
];

const configRequest = (
  packages: readonly WorkspacePackage[],
  isReleased: (path: string, version: string) => boolean = always,
) => ({
  packages,
  names: ["@xonovex/eslint-config-base", "@xonovex/prettier-config"],
  bumpType: "patch" as const,
  preid: undefined,
  exact: undefined,
  isReleased,
});

describe("planLockstep release lines", () => {
  it("moves a released dependent together with its whole release line", () => {
    const plan = planLockstep(configRequest([...cyclicLine(), ...cliLine()]));

    const byName = new Map(
      plan.dependents.map((dependent) => [dependent.name, dependent]),
    );
    expect(byName.get("@xonovex/cli")?.pkg).toEqual({
      name: "@xonovex/cli",
      version: "0.3.1",
      devDependencies: {"@xonovex/eslint-config-base": "0.1.23"},
      optionalDependencies: {
        "@xonovex/cli-linux-x64": "0.3.1",
        "@xonovex/cli-win32-x64": "0.3.1",
      },
    });
    for (const platform of [
      "@xonovex/cli-linux-x64",
      "@xonovex/cli-win32-x64",
    ]) {
      expect(byName.get(platform)).toMatchObject({
        previousVersion: "0.3.0",
        newVersion: "0.3.1",
        referenceCount: 0,
        withReleaseLine: true,
      });
    }
    expect(byName.get("@xonovex/cli")?.withReleaseLine).toBe(true);
    expect(byName.get("@xonovex/cli-github")).toMatchObject({
      newVersion: undefined,
      withReleaseLine: false,
      referenceCount: 2,
      pkg: {
        version: "0.0.0",
        optionalDependencies: {
          "@xonovex/cli-linux-x64": "0.3.1",
          "@xonovex/cli-win32-x64": "0.3.1",
        },
      },
    });
  });

  it("reaches the launcher from a platform package that is the dependent", () => {
    const packages = [...cyclicLine(), ...cliLine("0.3.0", "cli-linux-x64")];

    const plan = planLockstep(configRequest(packages));

    expect(
      plan.dependents
        .filter((dependent) => dependent.newVersion === "0.3.1")
        .map((dependent) => dependent.name)
        .toSorted(),
    ).toEqual([
      "@xonovex/cli",
      "@xonovex/cli-linux-x64",
      "@xonovex/cli-win32-x64",
    ]);
  });

  it("counts a line as released when any of its packages was released", () => {
    const plan = planLockstep(
      configRequest([...cyclicLine(), ...cliLine()], (path) =>
        path.includes("cli-win32-x64"),
      ),
    );

    expect(
      plan.dependents.find((dependent) => dependent.name === "@xonovex/cli")
        ?.newVersion,
    ).toBe("0.3.1");
  });

  it("keeps a never-released line at its version and moves only the reference", () => {
    const plan = planLockstep(
      configRequest([...cyclicLine(), ...cliLine("0.1.0")], () => false),
    );

    expect(plan.dependents.map((dependent) => dependent.name)).toEqual([
      "@xonovex/cli",
    ]);
    expect(plan.dependents[0]).toMatchObject({
      newVersion: undefined,
      withReleaseLine: false,
      pkg: {
        version: "0.1.0",
        devDependencies: {"@xonovex/eslint-config-base": "0.1.23"},
      },
    });
  });

  it("does not join packages whose versions differ from the pin holder", () => {
    const packages = [
      ...cyclicLine(),
      workspacePackage("app", {
        name: "@xonovex/app",
        version: "2.0.0",
        devDependencies: {"@xonovex/eslint-config-base": "0.1.22"},
        optionalDependencies: {"@xonovex/plugin": "1.0.0"},
      }),
      workspacePackage("plugin", {name: "@xonovex/plugin", version: "1.0.0"}),
    ];

    const plan = planLockstep(configRequest(packages));

    expect(plan.dependents.map((dependent) => dependent.name)).toEqual([
      "@xonovex/app",
    ]);
    expect(plan.dependents[0]?.withReleaseLine).toBe(false);
  });

  it("rejects a lockstep set that names only part of a release line", () => {
    expect(() =>
      planLockstep({
        packages: cliLine(),
        names: ["@xonovex/cli", "@xonovex/cli-linux-x64"],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow(
      "the lockstep set splits the release line of @xonovex/cli; add @xonovex/cli-win32-x64",
    );
  });

  it("accepts a lockstep set that names a whole release line", () => {
    const plan = planLockstep({
      packages: cliLine(),
      names: [
        "@xonovex/cli",
        "@xonovex/cli-linux-x64",
        "@xonovex/cli-win32-x64",
      ],
      bumpType: "minor",
      preid: undefined,
      exact: undefined,
      isReleased: always,
    });

    expect(plan.members.map((member) => member.pkg.version)).toEqual([
      "0.4.0",
      "0.4.0",
      "0.4.0",
    ]);
  });

  it("moves the named packages of a line that holds a nameless package", () => {
    const nameless = workspacePackage("cli-extra", {
      version: "0.3.0",
      optionalDependencies: {"@xonovex/cli-linux-x64": "0.3.0"},
    });

    const plan = planLockstep(
      configRequest([...cyclicLine(), ...cliLine(), nameless]),
    );

    expect(
      plan.dependents.find((dependent) => dependent.name === "@xonovex/cli")
        ?.newVersion,
    ).toBe("0.3.1");
    expect(
      plan.dependents.find((dependent) => dependent.path === nameless.path),
    ).toMatchObject({
      newVersion: undefined,
      pkg: {
        version: "0.3.0",
        optionalDependencies: {"@xonovex/cli-linux-x64": "0.3.1"},
      },
    });
  });

  it("names a nameless package of a split line by its path", () => {
    const nameless = workspacePackage("cli-extra", {
      version: "0.3.0",
      optionalDependencies: {"@xonovex/cli-linux-x64": "0.3.0"},
    });

    expect(() =>
      planLockstep({
        packages: [...cliLine(), nameless],
        names: [
          "@xonovex/cli",
          "@xonovex/cli-linux-x64",
          "@xonovex/cli-win32-x64",
        ],
        bumpType: "minor",
        preid: undefined,
        exact: undefined,
        isReleased: always,
      }),
    ).toThrow(`add ${nameless.path}`);
  });
});
