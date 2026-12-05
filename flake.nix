{
  description = "Advent of Code 2026";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
  };

  outputs = inputs@{
    flake-parts,
    ...}
  : flake-parts.lib.mkFlake { inherit inputs; } {
    systems = ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"];

    perSystem = { config, self', inputs', pkgs, system, ... }: {
      packages.default = pkgs.stdenv.mkDerivation {
        pname = "aoc26";
        version = "0.1.0";

        src = ./.;
        buildInputs = [ pkgs.go_1_24 ];

        goPackages = ps: with ps; [ ];
      };

      devShells.default = pkgs.mkShell {
        buildInputs = with pkgs; [
          go_1_26
          gopls
          go-tools
          gotools
          delve
          golangci-lint
          pre-commit
        ];

        shellHook = ''
          pre-commit install || true
        '';
      };
    };
  };
}
