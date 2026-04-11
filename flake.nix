{
  description = "ainym - AI proxy development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        py = pkgs.python312;
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            # Go toolchain
            go_1_26
            gopls
            gotools

            # JavaScript / TypeScript runtime
            bun
            nodejs

            # Python (ners/) + uv — must use Nix-built CPython on NixOS (uv’s downloaded
            # interpreters are generic glibc binaries and fail with stub-ld).
            py
            uv
          ];

          shellHook = ''
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
            echo " ainym dev environment"
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
            echo " Go:     $(go version | awk '{print $3}')"
            echo " Bun:    $(bun --version)"
            echo " Node:   $(node --version)"
            echo " Python: $(${py}/bin/python3 --version)"
            echo " uv:     $(uv --version)"
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

            # Force uv to use this interpreter; do not download foreign Pythons.
            export UV_PYTHON="${py}/bin/python3"
            export UV_PYTHON_DOWNLOADS=never
          '';
        };
      }
    );
}
