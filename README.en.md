<div align="center">

# fastMklink

*A lightweight Windows GUI for creating symbolic links with `mklink`*

[中文](README.md) · English

</div>

---

fastMklink is a lightweight Windows desktop utility built with [Wails](https://wails.io) 3 + Vue 3 + [daisyUI](https://daisyui.com) 5 (Tailwind CSS 4). It wraps the `mklink` command in a graphical interface, so you no longer need to assemble paths by hand in a terminal.

## Features

- **Four link types**: file symbolic link (`mklink`), directory symbolic link (`/D`), directory junction (`/J`), and hard link (`/H`)
- **Multiple ways to add a source**: drag and drop files/folders from Explorer, use the native picker dialog, or paste a path directly
- **Smart prefill**: detects the source type, suggests the appropriate link type, and automatically fills in the target directory and link name
- **Command preview**: shows the exact `mklink` command before it runs, with one-click copy
- **Name conflict protection**: stops creation when a file with the same name already exists, and offers a suggested name to retry or cancel
- **Privilege check on startup**: detects symbolic-link permissions (administrator / Developer Mode) and can relaunch the app elevated in one click
- **History**: a dedicated page that records both successful and failed operations, with config reuse (one click back to the create page) and reveal-in-Explorer
- **Shortcuts**: `Ctrl + Enter` creates the link; target directory and link type are remembered
- **Theming** (Settings page): built-in day and night presets (customized daisyUI `light`/`dark` themes); or pick 4 base colors (background, surface, text, accent) and all semantic color variables are derived automatically
- **Import CSS**: apply any `.css` file to override the UI colors. The content is snapshotted into the app data directory, so moving or deleting the original file has no effect. Reload and one-click removal are supported
- **UI components**: card, btn, input, join, alert, toast, list, badge, kbd, fieldset, and more use daisyUI 5 component classes

## Requirements

- Go 1.26+
- Node.js 22+ (with npm)
- [Wails CLI v3](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

## Development

```bash
# Install frontend dependencies
cd frontend && npm install

# Dev mode (Go + frontend hot reload)
wails3 dev

# Regenerate TypeScript bindings after changing Go service methods
wails3 generate bindings -ts .
```

## Build

```bash
wails3 build
```

The output is `bin/fastmklink.exe` — a single portable file with no installation required.

## About Permissions

Creating **symbolic links** (file or directory) usually requires administrator privileges, or Windows **Developer Mode** enabled (Settings → System → For developers).
**Directory junctions** (`/J`) and **hard links** (`/H`) generally work without elevation.
When a link fails, the result panel shows the raw `mklink` error output along with a matching hint.

## Local Storage

- History: `%APPDATA%\fastMklink\history.json`
- Imported CSS snapshot: `%APPDATA%\fastMklink\theme.css`
- Theme & preferences: `localStorage` (keys `fastmklink:theme`, `fastmklink:targetDir`, `fastmklink:linkType`)

## Acknowledgments

- Application framework: [Wails](https://wails.io) 3 (Lea Anthony, MIT License) — a Go backend plus the native WebView for building lightweight desktop apps
- UI components & theming: [daisyUI](https://daisyui.com) 5 (Saad Eghei, MIT License), built on Tailwind CSS 4; see `frontend/src/style.css`
