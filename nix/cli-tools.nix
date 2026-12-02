# The Go command-line tools as Nix packages, built from this checkout, so a
# flake can install them without the npm launcher and its binary packages.
# Each build reads only its module and the modules its go.mod replaces, so a
# change elsewhere in the repository leaves the packages as they are.
{ pkgs }:
let
  inherit (pkgs) lib;
  root = ../.;
  tools = lib.importJSON ./cli-tools.json;

  build =
    name:
    {
      directory,
      versionPackage,
      vendorHash,
    }:
    let
      moduleRoot = root + "/${directory}";
      goMod = lib.splitString "\n" (builtins.readFile (moduleRoot + "/go.mod"));
      modulePath = lib.removePrefix "module " (lib.findFirst (lib.hasPrefix "module ") null goMod);
      replaced = lib.concatMap (
        line:
        let
          target = builtins.match ".*=> (\\.[^ ]*)" line;
        in
        lib.optional (target != null) (moduleRoot + "/${builtins.head target}")
      ) goMod;
      manifest = lib.importJSON (moduleRoot + "/package.json");
      versionVariable =
        if versionPackage == "main" then "main.version" else "${modulePath}/${versionPackage}.version";
    in
    pkgs.buildGoModule.override { go = pkgs.go_1_27; } {
      pname = name;
      inherit (manifest) version;
      inherit vendorHash;
      src = lib.fileset.toSource {
        inherit root;
        fileset = lib.fileset.unions ([ moduleRoot ] ++ replaced);
      };
      modRoot = directory;
      subPackages = [ "cmd/${name}" ];
      env.CGO_ENABLED = 0;
      ldflags = [
        "-s"
        "-w"
        "-X ${versionVariable}=${manifest.version}"
      ];
      meta = {
        description = lib.removeSuffix " (Go implementation)" manifest.description;
        homepage = "https://github.com/xonovex/platform/tree/main/${directory}";
        license = lib.licenses.mit;
        mainProgram = name;
      };
    };
in
lib.mapAttrs build tools
