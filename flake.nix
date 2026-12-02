{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    # Agent packaging (claude-code, codex, …). Packaging ONLY — isolation is out
    # of scope upstream. Pinned by flake.lock to a rev; consumers pin via the
    # lock alone. Do NOT set `inputs.nixpkgs.follows` against it — that breaks its
    # binary-cache hits. Substituting prebuilt agents from cache.numtide.com is a
    # deliberate TRUST EXPANSION (key niks3.numtide.com-1:DTx8wZduET09hRmMtKdQDxNNthLQETkc/yaX7M4qK0g=);
    # we do not enable it here, so agents build from source.
    llm-agents.url = "github:numtide/llm-agents.nix";
  };

  outputs = { nixpkgs, llm-agents, ... }:
    let
      inherit (nixpkgs) lib;
      supportedSystems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
      forAllSystems = lib.genAttrs supportedSystems;

      # One module per tool group. A module returns `packages` and `shellHook`,
      # each optional. The shell hooks run in this order.
      modules = [
        ./nix/general.nix
        ./nix/node.nix
        ./nix/go.nix
        ./nix/k8s.nix
        ./nix/shell.nix
        ./nix/release.nix
        ./nix/ci.nix
        ./nix/docker.nix
        ./nix/browser.nix
      ];
      load = system:
        map (file: import file { pkgs = nixpkgs.legacyPackages.${system}; }) modules;

      # The agent image (dockerTools) is Linux-only; scope the smoke outputs that
      # realize it to Linux systems.
      linuxSystems = [ "x86_64-linux" "aarch64-linux" ];
      forLinux = lib.genAttrs linuxSystems;

      # A lightweight agent env (hello stands in for an llm-agents agent) that
      # exercises agent-env.nix + mkAgentImage.nix end to end without a heavy
      # build — the smoke fixture for both the devShell and the image.
      agentTestEnv = system:
        let pkgs = nixpkgs.legacyPackages.${system};
        in (import ./nix/agent-env.nix { inherit pkgs; }) {
          agent = pkgs.hello;
          packages = [ pkgs.coreutils ];
          name = "agent-test";
        };
    in
    {
      devShells = forAllSystems (system:
        let loaded = load system; in
        {
          # The one development shell of the repository. direnv and CI enter it,
          # and every Moon task runs with its tools.
          default = nixpkgs.legacyPackages.${system}.mkShell {
            packages = lib.concatMap (module: module.packages or [ ]) loaded;
            shellHook = lib.concatStringsSep "\n" (map (module: module.shellHook or "") loaded);
          };

          # Smoke: agent-env.nix resolves a devShell from one closure.
          agentEnvTest = (agentTestEnv system).devShell;
        });

      # The Go command-line tools, for `nix run`, `nix profile install` and
      # flakes that take this repository as an input.
      packages = forAllSystems (system:
        import ./nix/cli-tools.nix { pkgs = nixpkgs.legacyPackages.${system}; }
        // lib.optionalAttrs (builtins.elem system linuxSystems) {
          # Smoke: mkAgentImage.nix builds a streamLayeredImage from the closure.
          agentImageTest = (agentTestEnv system).image;
        });

      checks = forLinux (system:
        let pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          # `nix flake check` builds the test image.
          agentImageTest = (agentTestEnv system).image;

          # Locks llm-agents.nix into flake.lock and eval-checks the
          # packages.<system>.<name> attr path WITHOUT building a heavy agent
          # (reads `.name` only).
          llmAgentsPinned = pkgs.runCommand "llm-agents-pinned"
            {
              rev = llm-agents.rev or "unlocked";
              agentName = llm-agents.packages.${system}.claude-code.name;
            } ''
            printf '%s @ %s\n' "$agentName" "$rev" > "$out"
          '';
        }
      );

      # The real agent image the operator references (claude-code + base
      # toolchain), built from the SAME pinned flake.lock + agent-env.nix as the
      # CLI provisions — the same content-addressed store-path closure (compare
      # `nix path-info -r`, not layer bytes). It lives under legacyPackages so
      # `nix flake check` does not build the heavy agent closure; CI builds it on
      # demand (`nix build .#legacyPackages.<system>.agentImage`) and pushes it
      # digest-pinned (`created` defaults to the epoch — never `now`).
      legacyPackages = forLinux (system:
        let pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          agentImage = ((import ./nix/agent-env.nix { inherit pkgs; }) {
            agent = llm-agents.packages.${system}.claude-code;
            name = "agent";
          }).image;
        }
      );
    };
}
