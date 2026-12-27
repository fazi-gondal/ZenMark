# ZenMark

**A modern, GPU-rendered native Markdown editor built with Go and [MyGo](https://github.com/egoist/mygo).**

ZenMark combines a smooth, responsive native UI with a fully featured Markdown writing and editing experience. It aims to bring powerful document editing, rich Markdown rendering, and distraction-free writing together in a cross-platform application.

### Why ZenMark?

The name represents two ideas:

- **Zen** — A calm, focused writing environment powered by a GPU-rendered native UI. Smooth interactions, responsive layouts, and a consistent experience across platforms.
- **Mark** — A complete Markdown editing experience, built around standard Markdown and extended document formats.

### Markdown support

ZenMark aims to support a comprehensive Markdown ecosystem:

- **CommonMark** — Standard Markdown syntax and document structure.
- **GitHub Flavored Markdown (GFM)** — Tables, task lists, strikethrough, autolinks, and other extensions.
- **LaTeX** — Mathematical expressions, inline equations, and display math.
- **Mermaid** — Diagrams and flowcharts directly inside Markdown documents.

### Writing and editing experience

The planned experience includes:

- Native Markdown source editor and live preview.
- Split editing and preview with synchronized scrolling.
- Rich-text / WYSIWYG editing.
- Syntax-highlighted code blocks.
- Document tabs and workspace management.
- Focus mode and customizable typography.
- HTML export and PDF printing.
- Light and dark themes.
- Desktop and mobile support.

### Technology

Built with **Go and MyGo**, using GPU-rendered native UI instead of relying on a web-based application shell. The goal is to keep the application native while making Markdown parsing, rendering, document management, and export reusable across platforms.

**ZenMark — Write in Markdown. Stay in Zen.**

# ZenMark

Native Markdown editor built with [MyGo](https://github.com/egoist/mygo) (Go). Aims for a Markpad-like writing experience without porting Svelte, Monaco, or Tauri.

**Status:** Phase 1 in progress — native shell with real `ui/editor` source pane, live `ui/markdown` preview, formatting toolbar, File menu (New/Open/Save/Export HTML), document model, and unit tests.

Implemented packages (not stubs):

- `internal/document` — buffer-backed document, dirty tracking
- `internal/settings` — theme/preview/typography prefs
- `internal/files` — native open/save dialogs
- `internal/markdown` — heading extraction + HTML export helper
- `internal/export` — HTML export
- `internal/ui/editor` — MyGo code editor + format commands
- `internal/ui/preview` — live Markdown preview
- `internal/ui/workspace` — toolbar, split layout, status bar
- `internal/app` — menus, window lifecycle, commands

Run: `go tool mygo dev` (or `go run .`).

## Stack

- Go + MyGo (`github.com/egoist/mygo`)
- Desktop first; `mygo.json` already sets iOS 17+ and Android API 26 mins

## Principles

1. **Markdown text is the source of truth** — even if rich-text editing comes later.
2. **Rendering stays independent of UI** — reuse for HTML export and PDF.
3. **Document state ≠ window state** — so multi-window and mobile stay possible.
4. **Platform I/O behind interfaces** — file access and printing differ per OS.
5. **Export/PDF independent of the editor screen.**

## Package map

| Package | Role |
| --- | --- |
| `internal/app` | Lifecycle and commands |
| `internal/ui` | MyGo views (shell, editor, preview, …) |
| `internal/document` | Buffers, dirty state, autosave, recovery |
| `internal/markdown` | Parse, extensions, render |
| `internal/files` | Open/save, watchers, images |
| `internal/export` | HTML / print / PDF |
| `internal/workspace` | Sessions, recent docs |
| `internal/settings` | Appearance, typography, shortcuts |
| `internal/platform` | Desktop / mobile specifics |

## Run

Requires the MyGo toolchain (`go` + `mygo`). From the repo root:

```bash
go run .
```

See [docs/development.md](docs/development.md) for package notes.
