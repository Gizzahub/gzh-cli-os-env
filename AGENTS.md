# gzh-cli-os-env

## Development workflow

Agents follow `gzh-cli-devbox:AGENTS.md#development-workflow` for the shared
board, worktree lifecycle and verification rules. Use this repository's
`.ce/task-runtime.yaml` and keep cards and receipts in the DevBox.
For documentation edits, check the diff and relevant links or configuration.

- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

OS/Desktop Environment Configuration Library for gzh-cli ecosystem.

Use [the CI declaration](dva.yml) and `dva ci --list --json` to choose a gate.
Follow `quality:verification-workflow` for evidence. The optional `dva ci context`
profile requires CE and checks resolved documentation references locally.

## Quick Start

```bash
make build     # Build
make test      # Run tests
make check     # fmt + lint + test
```

## Key API

```go
import osenv "github.com/gizzahub/gzh-cli-os-env/cmd/os-env"

cmd := osenv.NewRootCmd()  // used by gzh-cli wrapper
```

## Platform Support

| Feature | KDE Plasma | GNOME | macOS | Windows |
|---------|------------|-------|-------|---------|
| Detection | ✅ | ✅ | ✅ | ✅ |
| Power | ✅ (sysfs/upower) | ✅ (sysfs/upower) | ✅ | ✅ (wmic/CIM) |
| System (hosts) | ✅ | ✅ | ✅ | ✅ (read) |
| System (locale/timezone) | ✅ | ✅ | ✅ | ✅ |
| Display | ✅ (xrandr/wlr) | ✅ (xrandr/wlr) | ✅ | ✅ (wmic) |
| Shortcuts | ✅ (kglobalaccel) | ✅ (gsettings) | ✅ | ✅ (accessibility) |
| Input (keyboard) | ✅ (setxkbmap) | ✅ (gsettings) | ✅ | ✅ (WinUserLanguageList) |
| Backup (snapshot) | ✅ | ✅ | ✅ | ✅ |
| Backup apply (locale/tz) | ✅ | ✅ | ✅ | set unsupported |
| Sync (local remote dir) | ✅ | ✅ | ✅ | ✅ |

## Module

`github.com/gizzahub/gzh-cli-os-env` — Go 1.26+

## Status

**Rebuild complete (Phases 1–6) + restore apply + minimal remote sync.**
macOS/Linux/Windows read paths + backup create/restore/diff; `backup restore
--apply` writes locale/timezone on macOS/Linux (injectable DomainWriter).
`os-env sync status|push|pull --remote <local-dir>` mirrors the backup archive
(secret allowlist: `manifest.json` only). Network git URLs are not dialed
directly — clone first, then pass the local path. The rebuild plan and
card were retired from the gzh-cli-devbox board in `ade1c0d` (2026-09-12);
read them from its history: `tasks/_archive/plan/GZH_CLI_OS_ENV.md` and
`tasks/_archive/P2-os-env-rebuild-continue.md` at `ade1c0d^`.

## CLI output v2

Use detect --json for structured detection. Backup create and sync pull take --output-file instead of -o for archive paths.

Declare each Cobra command at construction with gzh-cli-core/cli.
Use AddOutputV2Flags for documents and DeclareTextOutput for text or help.
Keep child arguments, saved artifacts and terminal output separate.
Explicit flags override GZH_OUTPUT and agent detection. JSON defaults to full,
pretty output. --llm selects compact summary JSON. Without a projection the
summary keeps all fields. Use --json --compact for one-line full results.
The CI test TestCLIOutputPolicy checks the registered tree including hidden commands.
