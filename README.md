# Sylos

Sylos is a self-hosted migration platform. One binary runs the API and serves the web UI.


## Quick start (developers)

```bash
git clone https://github.com/Project-Sylos/Sylos.git
cd Sylos

# Sibling repos required for local `replace` builds (see Sylos-Dev-Utils clone_repos.sh)
# Sylos-API, Sylos-UI, Migration-Engine, Sylos-FS, Spectra, Go-Path-Linter
# Optional: ln -sfn ../Sylos-UI ui   # Vite convenience; make/CI do this too

make build
./bin/sylos
```

By default Sylos:

- Listens on port **8086**
- Serves the embedded web UI
- Stores data under `<executable-dir>/data` (portable next to the binary; override with `--data-dir` or `SYLOS_DATA_DIR`)
- Requires an OS keyring for the install master key
- Opens a browser when healthy
- If Sylos is already healthy on that port, a second launch only opens the UI and exits
- Release packages include an `Open Sylos UI` shortcut to `http://localhost:8086/` (Linux `.desktop`, Windows `.url`). The server must already be running.

First launch walks you through creating an admin account. Admins can shut down the process from **Settings → Danger zone → Shut down Sylos** (signs out via `POST /api/auth/logout` with `{ "apiShutdown": true }` when they are the last live session).

### CLI flags

| Flag | Description |
|------|-------------|
| `--no-browser` | Start the server without opening a browser |
| `--api-only` | Serve the API only (no embedded UI) |
| `--port PORT` | Override the HTTP port (default 8086) |
| `--data-dir DIR` | Override the data directory (default: `<executable-dir>/data`) |

There is no `config.yaml`. Defaults are baked into the binary.

### Tests before compile

`make build` and `make release` run `make test-all` first: `go test ./... -count=1` in this repo and each present replace sibling (`Sylos-API`, `Migration-Engine`, `Sylos-FS`, `Spectra`, `Go-Path-Linter`). Missing siblings are skipped. If any suite fails, the run finishes the rest, prints a short summary of which repos failed (full FAIL lines and traces stay above), and exits without compiling. Use `make test` for this repo only.

### Cloud OAuth apps (release builds)

Non-Google provider apps (Dropbox, Box, OneDrive, SharePoint) are baked at link time from committed files:

| File | Role |
|------|------|
| [`oauth.env`](./oauth.env) | Provider client IDs / secrets / optional Microsoft tenant IDs as `enc:…` values |
| [`oauth.key`](./oauth.key) | Build key used to reveal those values (`make oauth-genkey` once if missing) |

Workflow:

1. Put plaintext values in `oauth.env` (blank line skips that provider).
2. Run `make oauth-encrypt` so non-empty values become `enc:…`.
3. `make build` / `make release` reveal with `oauth.key` and pass them through `-ldflags`.

The key and ciphertext are both in the repo on purpose. That keeps secrets out of plain git diffs and casual scanners; it is not a secrecy boundary. A release binary still embeds the revealed values. Admins can override apps in Settings. Google Drive remains bring-your-own-app.

When ldflags did not bake credentials (for example `go run` from this tree), startup loads `oauth.env` + `oauth.key` from the working directory if present and fills empty builtin slots before seeding `sylos.api`.

The **Release** workflow runs `make release` the same way. If siblings are private, set Actions secret `SIBLING_CHECKOUT_TOKEN`.

## Building from source

Requires Go matching `go.mod`, Node.js/npm (to produce `internal/ui/dist`), and sibling repos for `replace` directives:

```
Sylos/                  ← this repo (unified binary)
Sylos-API/              ← API server library
Sylos-UI/               ← web UI (optional symlink at ui/ → ../Sylos-UI)
Migration-Engine/       ← migration SDK
Sylos-FS/               ← filesystem adapters
```

```bash
make build     # test-all → ui/dist → bin/sylos
make run       # build + run
make test-all  # sibling go test suites only
make release   # test-all → UI → linux + windows amd64 zips under dist/
make release-binaries VERSION=0.8.1  # stage dist/linux + dist/windows, then zip (needs ui/dist)
make clean
```

`make build` writes `bin/sylos` plus `bin/Open Sylos UI.desktop`.

`make release` / `make release-binaries` stage:

- `dist/linux/` — `sylos` + `Open Sylos UI.desktop`
- `dist/windows/` — `sylos.exe` + `Open Sylos UI.url`

then zip those into `dist/sylos-<version>-linux-amd64.zip` and `dist/sylos-<version>-windows-amd64.zip` (`CGO_ENABLED=0`; Windows cross-compile from Linux works). Each zip extracts to a folder with the binary and shortcut. Version comes from an exact git tag (`v0.8.1` → `0.8.1`) or `VERSION=...`.

Compile only needs a filled `internal/ui/dist` for `go:embed`. The `ui/` symlink is a local Vite convenience; a release builds assets from the Sylos-UI sibling.

## Developing individual components

**API only** (Sylos-API):

```bash
cd ../Sylos-API
go run .
```

**UI only** (Sylos-UI, with API elsewhere):

```bash
cd ui   # or ../Sylos-UI
npm install --legacy-peer-deps
npm run dev   # http://127.0.0.1:3000 → API at http://localhost:8086
```

## Under Construction Note

This repo is under active development. For early alpha testing and contributor coordination, use [GitHub Discussions](https://github.com/orgs/Project-Sylos/discussions).

## Related repositories

| Repo | Role |
|------|------|
| [Sylos-API](https://github.com/Project-Sylos/Sylos-API) | REST API and Migration Engine bridge |
| [Sylos-UI](https://github.com/Project-Sylos/Sylos-UI) | React web UI |
| [Migration-Engine](https://github.com/Project-Sylos/Migration-Engine) | Core migration SDK |
| [Sylos-FS](https://github.com/Project-Sylos/Sylos-FS) | Filesystem adapters |
| [Spectra](https://github.com/Project-Sylos/Spectra) | Synthetic filesystem simulator |
