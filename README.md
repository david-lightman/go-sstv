# Go-SSTV

Go-SSTV is a cross-platform desktop SSTV application written in Go. It provides a WYSIWYG transmit workflow, basic receive and demodulation support, message templating, RX correction controls, and session-based TX/RX media management.

This project is still under active development. `v0.2.1` is the current early operator release and includes both transmit and receive workflows in the desktop UI, but it should still be treated as an early operator build rather than a finished general-use release.

## Current Capabilities

- Martin 1 transmit path with live image composition.
- Martin 1 receive path with auto-detect, image start/reset handling, and RX gallery history.
- Variable templating for values such as `$STATION`, `$GRID`, `$RPT`, and other station metadata.
- RX phase and skew correction in the main operator panel.
- Drag-and-drop TX gallery management.
- Optional CW ID appended after transmission.
- Per-user config, templates, and custom report text overrides stored under `$HOME/.gosstv/`.

## Architecture

- Language and GUI: Go with Fyne v2.
- UI and operator workflow: `internal/ui`.
- Workflow/controller layer: `internal/workflow`.
- Audio capture and playback: `internal/audio`.
- Modem encode/decode logic: `internal/modem`.
- Image composition and rendering: `internal/rendering`.
- Message templates and report presets: `internal/message`.

The application follows a service-oriented structure with the UI orchestrating controller, audio, modem, rendering, and persistence services.

## Persistence

User-specific state is stored under `$HOME/.gosstv/`.

- `config.json`: station metadata, UI preferences, RX settings, and gallery references.
- `templates.json`: user-created message templates.
- `reports.json`: user-added report text entries.
- `gallery/`: managed TX gallery images copied into the app data directory.

Shipped defaults should live in the repository and, where appropriate, be embedded into the binary. User files override or extend those built-in defaults.

## Supported Modes

- Martin 1 TX
- Martin 1 RX

Scottie 1 and Robot 36 are still UI-visible targets, but they are not complete end-to-end modem implementations yet.

## Operator Workflow

- Compose a TX image in the main editor.
- Enter QSO data and message text in the right-side operator panel.
- Transmit with the current mode selection.
- Monitor RX in the main RX display.
- Use RX correction controls for phase and skew when needed.
- Review completed receives in the RX Gallery tab.

## Keyboard Shortcuts

Use `Cmd` on macOS or `Ctrl` on Windows/Linux.

| Shortcut | Action |
|---|---|
| `Cmd/Ctrl + Enter` | Start or abort transmission |
| `Cmd/Ctrl + P` | Cycle text position |
| `Cmd/Ctrl + B` | Toggle text background box |
| `Cmd/Ctrl + Backspace` | Clear TX background |
| `Cmd/Ctrl + D` | Clear TX background |
| `Cmd/Ctrl + Plus (+)` | Increase font size |
| `Cmd/Ctrl + Minus (-)` | Decrease font size |
| `Cmd/Ctrl + R` | Focus remote-station field |
| `Cmd/Ctrl + E` | Focus message editor |

## Build

The UI is built with Fyne.

```bash
make mac
```

Other platform targets can be added through the same build pipeline, but platform packaging and signing are not fully finalized.

## Status

`v0.2.1` is the current tagged release target in this repository. It includes the first integrated TX and RX desktop workflow, but the project is still in active development.
