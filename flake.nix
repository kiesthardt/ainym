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
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            # Go toolchain
            go
            gotools        # goimports, godoc, etc.
            gopls          # Go language server
            goenv          # Go version manager

            # JavaScript / TypeScript runtime
            bun            # All-in-one JS/TS runtime (replaces Node for most tasks)
            nodejs         # LTS Node.js (required by some tooling)
            nodePackages.typescript
            nodePackages.typescript-language-server

            # Node version management (nvm-compatible, nix-friendly)
            fnm            # Fast Node Manager – drop-in nvm replacement

            # General dev tools
            git
            direnv
            jq
            curl
          ];

          shellHook = ''
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
            echo " ainym dev environment"
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
            echo " Go:   $(go version | awk '{print $3}')"
            echo " Bun:  $(bun --version)"
            echo " Node: $(node --version)"
            echo " fnm:  $(fnm --version)"
            echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

            # Initialise fnm so 'fnm use' / 'fnm install' work in this shell
            eval "$(fnm env --use-on-cd)"
          '';
        };
      }
    );
}
