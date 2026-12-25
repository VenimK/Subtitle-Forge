# Subtitle Forge

Two independent Go modules, no workspace file:

- **repo root** (`go.mod`, `gmmmkvsubsextract`, Go 1.22): the original CLI extraction tool (`main.go`), driven through `gocmd` + `logrus`. No tests here.
- **`fyne-gui/`** (own `go.mod`, Go 1.24.4, Fyne v2.6.1): the app most changes land in. The two modules cannot import each other — do not move code between them.

## Verify

```bash
cd fyne-gui
go test ./...                 # single test: go test -run TestName ./...
go vet ./...
```

CI runs **no** test step, so tests must be run locally before tagging. `fyne-gui` tests need no external services.

## Build gotchas

- `go build` in the repo root overwrites the **tracked** binary `gmmmkvsubsextract`; check `git status` before committing anything else.
- GUI builds need CGO + gcc: `cd fyne-gui && go build -o build/subtitle-forge-mac` (Linux: `gcc libgl1-mesa-dev xorg-dev`; Windows: MinGW/MSYS2).
- macOS binaries need `-ldflags="-linkmode=external"` (LC_UUID, required by Sequoia), `CGO_ENABLED=1`, `MACOSX_DEPLOYMENT_TARGET=13.0`.
- `fyne-gui/build.sh` (`--all`, `--bundle-deps`, `--version=*`) is the real build entry point; shipped flags are a public contract. `fyne-gui/Makefile` sets `SCRIPTS_DIR = ../scripts`, which **does not exist** — don't trust its targets.

## Release flow

Pushing a `v*`/`V*` tag runs `.github/workflows/release.yml`. Bump all of these together, then tag:

1. README title line (`# Subtitle Forge V…`)
2. `VERSION=` in `fyne-gui/build.sh`
3. `AppVersion` default in `fyne-gui/update_checker.go` (CI overrides it with `-X 'main.AppVersion=<tag>'`, so the source value only matters for local builds)

Workflow facts worth knowing before editing it:

- Matrix `output_name` / `artifact_name` are the names users download — renaming them breaks existing links. The macOS pair is the exception: those two names are hardcoded in the build step and its upload steps, because one job now builds both arches.
- One `macos-15-intel` job builds both macOS binaries — x86_64 natively, arm64 by cross-compiling (`CC="clang -target <arch>-apple-macos13.0"`) — after two matrix entries kept losing the runner queue. Go calls x86_64 `amd64`. When editing that step keep `GOARCH`/`CC` set per architecture inside the loop (a value leaking from the previous iteration builds the wrong binary), keep the `file`-based architecture check, and keep the `rm -rf "Subtitle Forge.app"` before each `fyne package`: both arches package into the same bundle directory.
- `release` has `needs: build` **and** `if: always()`, plus a "Collect the release assets" step that lists the artifact files that exist and warns about the ones that did not build — so a matrix job lost to runner capacity publishes the rest instead of skipping the release. Keep both halves: without `if: always()` the job is skipped, and without the collect step the old fixed file list failed on a path that was never uploaded.
- Fyne/fyne-tools CLI versions are pinned in the workflow on purpose; `@latest` has broken packaging before.
- `setup-go` pins Go 1.22, but `fyne-gui/go.mod` requires 1.24.4 — the build works because `GOTOOLCHAIN` (default `auto`) fetches the newer toolchain. Don't "fix" this by lowering the module's Go version.
- A run reads the workflow file from the ref it starts on, so a CI fix only takes effect from a ref that contains it; `workflow_dispatch` exists for exactly that, but a dispatched run cannot name the release after a tag.

## Code layout that is not obvious from names

- One file per tab (`extract_tab.go`, `insert_tab.go`, `convert_tab.go`, `libretranslate_tab.go`, `ai_translation.go`); new UI work belongs in the matching tab file, not `main.go`.
- Every visible string goes through i18n (`i18n.go` + `translations_*.go`). A key missing in one locale falls back to English silently; adding a language means updating both `supportedLanguages` and `SupportedLanguageCodes()`.
- Translated file names come from `translatedOutputName()` in `helpers.go` (`<base>.<code>.srt`) and the **caller** resolves the folder: an empty `outputDir` yields a relative name, which lands in the app's working directory, not next to the input file. Name files with `shortLangCode()`; GST still receives the full language name.
- The app shells out to external tools (mkvmerge/mkvextract, ffmpeg, tesseract, vobsub2srt, pgsrip and the GST venv under `~/.subtitle-forge/`). The Settings setup summary is built in `dependency.go` (`checkDependencies`, `featureReadinessSummary`), and helper install scripts are located with `findHelperScript` (`Libre-mac.sh`, `Libre-windows.ps1`, …) — a new tool needs a check and an install action there.
- Logs: `~/.subtitle-forge/logs/subtitle_forge_*.log` contains only `AppLog()` lines. The tab result panes (`appendToResults`, `appendLog`) are UI-only, so a failing translation session can leave no record of the path it wrote to.

## Windows

Two installers with two package managers: `install_dependencies.ps1` (winget, has a `-DryRun` switch) and `WindowsAIOInstaller.ps1` (bootstraps Chocolatey). Pick one path per change instead of mixing them; test installer edits with `-DryRun`. Tessdata lives under `%USERPROFILE%\tessdata_best`, so keep `$env:USERPROFILE` paths. CI PowerShell steps run `pwsh`.

## Working agreements

- Reply in English regardless of the language of the incoming message.
- `CLAUDE.md`, `.claude/`, `memory/`, `MEMORY.md`, `PROGRESS.md` are local-only and gitignored: never force-add them, and don't paste their content into committed files.
- The repo is public; rotate or revoke any token that has appeared in a chat.
