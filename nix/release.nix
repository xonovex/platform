{ pkgs }:
{
  # gh creates the GitHub releases of the agent command-line tools.
  packages = [
    pkgs.gh
  ];
}
