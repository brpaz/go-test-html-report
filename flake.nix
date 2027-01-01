{
  description = "CLI that generates HTML reports from go test results";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      # A flake cannot read git tags, so builds are identified by revision.
      version = self.shortRev or self.dirtyShortRev or "dev";
      mkPackage = pkgs: pkgs.callPackage ./nix/package.nix { inherit version; };
    in
    {
      overlays.default = final: _prev: {
        go-test-html-report = mkPackage final;
      };

      packages = forAllSystems (
        system:
        let
          package = mkPackage nixpkgs.legacyPackages.${system};
        in
        {
          default = package;
          go-test-html-report = package;
        }
      );
    };
}
