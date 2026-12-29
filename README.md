# ZenMark

**A fast, minimalist, GPU-rendered native Markdown editor built with Go and [MyGo](https://github.com/egoist/mygo).**

Created by **Faizan Gondal**, ZenMark is a standalone cross-platform Markdown writing and publishing environment with a responsive native UI, live preview, vector diagram and math rendering, custom themes, and high-fidelity HTML/PDF export.

---

## Features

### Writing & Editing
- **Native source editor** built on MyGo's `ui/editor` with syntax highlighting, line numbers, soft wrap, and undo/redo.
- **Adaptive formatting toolbar** (toggleable in Settings, ON by default):
  - Fast **Headings dropdown** (`H1`–`H6` with `Ctrl+1/2/3` shortcuts)
  - Inline formatting: **Bold**, **Italic**, **Underline**, **Strikethrough**, **Inline Code**, **Highlight (`<mark>`)**, **Subscript (`<sub>`)**, **Superscript (`<sup>`)**, **Keyboard (`<kbd>`)**
  - Blocks & lists: **Alert / Callout picker** (`Note`, `Tip`, `Important`, `Warning`, `Caution`), **Blockquote**, **Code Block**, **Bullet List**, **Sequential / Nested Ordered List**, **Checklist**
  - Insert tools: **Link**, **Image** (from URL or local device picker), **Table picker**, **Horizontal Rule**, **Inline Math**, **Display Math**, **Mermaid Diagram**
  - Shows every tool in one row in **Full Editor** mode and cleanly groups extra insert tools under **`+`** in **Split** mode.
- **Find & Replace Bar** (`Ctrl+F`) with live match counter, Match Case (`Aa`), Previous/Next (`Shift+Enter` / `Enter`), and Replace / Replace All.
- **Opt-in Vim mode** (`NORMAL` / `INSERT` / `VISUAL` motions and operators) with live status badge.
- **Zen Mode** (`Ctrl+Shift+Z`) for distraction-free writing.

### Live Preview & Extended Markdown
- **Real-time split preview** updating on every keystroke with draggable split handle, pane swap, and synchronized scrolling.
- **CommonMark & GFM**: Headings (`H1`–`H6`), tables with alternating rows, interactive task checkboxes, strikethrough, autolinks, footnotes, YAML frontmatter panel, and GitHub-style alerts/callouts with icons.
- **Pure-Go Mermaid diagrams** powered by [pele-go](https://github.com/Broderick-Westrope/pele-go) — colorful, frameless vector SVGs with styled syntax error banners.
- **Pure-Go LaTeX / Typst math** powered by [untie](https://github.com/caelyreth/untie) with the **embedded cross-platform STIX Two Math (OFL)** font (plus custom `.otf`/`.ttf`/`.ttc` override in Settings).
- **True `<sup>` and `<sub>` rendering** with raised and lowered baselines in both preview and exports.
- **Wikilinks & embeds** (`[[target#anchor|label]]`, `![[file]]`) and local image loading.

### Documents & Workspace
- **Home Page** with recent files, disambiguated filenames, and pinned window tags.
- **Tabs & Window Tags** with modified indicators and **unsaved-changes confirmation** (`Save / Don't Save / Cancel`) before closing dirty tabs.
- **Collapsible Sidebar** with live **Outline (TOC)** jumping both editor and preview, plus a **Folder Explorer**.
- **External file change detection** with auto-reload for clean files and a native side-by-side **Diff Overlay** for dirty files.
- **Atomic durable saves** and automatic session restoration.

### Themes & Typography
- Built-in **System**, **Light**, **Dark**, and **Sepia** themes.
- **VS Code theme JSON/JSONC import** with strict hex color validation.
- Independent editor & preview font size, line height, and zoom (`50%–300%`, `Ctrl+=`/`Ctrl+-`/`Ctrl+0`).

### Export (HTML & PDF)
- **Self-contained HTML5 export** with inline **Mermaid (`pele-go`)** and **LaTeX (`untie`)** SVGs, callouts with icons, colored task checkboxes, syntax-highlighted code blocks (via MyGo `ui/syntax`), and full typography styling.
- **Cross-platform PDF export** using MyGo's native system WebView **`Page.PrintToPDF`** (WebView2 on Windows, WKWebView on macOS, WebKitGTK on Linux) — non-blocking, repeating table headers across page breaks, no orphaned headings, and smart default filenames (`H1 → H2 → H3 → document title`).

---

## Keyboard Shortcuts

| Shortcut | Action |
| --- | --- |
| `Ctrl+N` | New document |
| `Ctrl+O` | Open file |
| `Ctrl+S` / `Ctrl+Shift+S` | Save / Save As |
| `Ctrl+W` | Close active tab |
| `F5` | Reload from disk |
| `Ctrl+F` | Find & Replace |
| `Ctrl+B` / `Ctrl+I` / `Ctrl+E` / `Ctrl+K` | Bold / Italic / Inline Code / Link |
| `Ctrl+1` / `Ctrl+2` / `Ctrl+3` | Heading 1 / 2 / 3 |
| `Ctrl+Shift+P` | Toggle preview |
| `Ctrl+Shift+O` | Toggle sidebar (Outline / Files) |
| `Ctrl+Shift+Z` | Toggle Zen Mode |
| `Ctrl+Shift+E` | Export PDF |
| `Ctrl+,` | Open Settings |
| `Ctrl+=` / `Ctrl+-` / `Ctrl+0` | Zoom In / Out / Reset |

---

## Architecture

| Package | Responsibility |
| --- | --- |
| `internal/app` | Window lifecycle, shortcuts, file watcher, dialogs, export actions |
| `internal/ui/shell` | Custom TitleBar, tabs, app menu popover, Outline/Files sidebar, StatusBar |
| `internal/ui/home` | Welcome page, recent files, pinned tags |
| `internal/ui/workspace` | Resizable `ui.SplitPercent`, view modes, synchronized scrolling |
| `internal/ui/editor` | Source editor, adaptive toolbar, popovers, FindBar, Vim mode |
| `internal/ui/preview` | Live `ui/markdown` preview, Mermaid/LaTeX SVGs, `sub`/`sup` handling |
| `internal/ui/dialogs` | Settings modal, Window Tag editor, external conflict DiffOverlay |
| `internal/ui/components` | Shared Fluent-style buttons, menus, badges, rounded `ModalFrame` |
| `internal/ui/icons` | Cached 24×24 stroke SVG icon registry |
| `internal/document` | Buffer-backed document model, reactive signals, dirty/conflict state |
| `internal/session` | Tabs, recent files, window tags, pinned tag groups, persistence |
| `internal/settings` | Atomic JSON preferences (appearance, editor, preview, math) |
| `internal/files` | Native open/save/image dialogs, atomic writes, folder listing, watcher |
| `internal/markdown` | Headings, deduplicated slugs, fold ranges, frontmatter, counts, wikilinks |
| `internal/diagram` | `pele-go` Mermaid → colorful vector SVG renderer with LRU cache |
| `internal/mathx` | `untie` TeX/Typst → vector SVG renderer with embedded STIX Two Math |
| `internal/theme` | Built-in palettes, Markdown theme builder, VS Code JSON importer |
| `internal/export` | Semantic HTML5 exporter with syntax highlighting & WebView PDF export |
| `assets/fonts` | Embedded OFL-licensed `STIXTwoMath-Regular.otf` |

---

## Getting Started

### Prerequisites
- **Go 1.27+**
- **MyGo `v1.0.0-beta.18`** (declared as a Go tool in `go.mod`)

### Run in development
```bash
go tool mygo dev
```

### Build
```bash
go build .
```

### Verify & test
```bash
go tool mygo vet .
CGO_ENABLED=0 go test -count=1 ./...
```

---

## Tech Stack
- **Language:** Go
- **UI Framework:** [MyGo](https://github.com/egoist/mygo) `v1.0.0-beta.18`
- **Diagrams:** [pele-go](https://github.com/Broderick-Westrope/pele-go)
- **Math Typesetting:** [untie](https://github.com/caelyreth/untie) + STIX Two Math (OFL)
- **Author:** Faizan Gondal

---

## License

See [LICENSE](LICENSE) for details.
