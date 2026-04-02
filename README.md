# ainym
AINYM - your AI proxy for anonymized LLM access

## Development environment

The project uses [Nix flakes](https://nixos.wiki/wiki/Flakes) and
[direnv](https://direnv.net) to provide a fully reproducible dev shell.
When you `cd` into the repository, direnv automatically activates the shell
and makes the following tools available:

| Tool | Purpose |
|------|---------|
| `go` | Go compiler and standard toolchain |
| `goenv` | Go version manager |
| `gopls` | Go language server |
| `bun` | All-in-one JavaScript/TypeScript runtime (replaces Node for most tasks) |
| `node` | LTS Node.js (required by some tooling) |
| `tsc` | TypeScript compiler |
| `fnm` | Fast Node Manager – nvm-compatible Node version manager |
| `jq` / `curl` | General dev utilities |

### Prerequisites

1. **Nix** with flakes enabled  
   ```bash
   # Single-user install (Linux / macOS):
   sh <(curl -L https://nixos.org/nix/install)
   ```
   Enable flakes in `~/.config/nix/nix.conf`:
   ```
   experimental-features = nix-command flakes
   ```

2. **direnv** (evaluates `.envrc` when you enter a directory)  
   ```bash
   nix profile install nixpkgs#direnv
   # Add the hook to your shell rc file, e.g. ~/.bashrc or ~/.zshrc:
   eval "$(direnv hook bash)"   # or zsh / fish
   ```

3. **nix-direnv** (caches the Nix shell so activation is instant after the first build)  
   ```bash
   nix profile install nixpkgs#nix-direnv
   ```

### First-time setup

```bash
git clone https://github.com/kiesthardt/ainym.git
cd ainym
direnv allow          # approve the .envrc; the shell activates automatically
```

After this, every time you enter the directory the dev shell is loaded
transparently.

### Managing Node versions with fnm

`fnm` is a fast, cross-platform nvm-compatible Node version manager.

```bash
# Install a specific Node version
fnm install 20

# Use a version in the current shell
fnm use 20

# Pin a version for the project (creates/updates .node-version)
fnm use --version-file-strategy=local 20
```

### Managing Go versions with goenv

`goenv` is available inside the shell if you need to switch Go versions:

```bash
goenv install 1.22.0
goenv local 1.22.0    # write a .go-version file for this project
```

