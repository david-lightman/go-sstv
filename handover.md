# Go-SSTV: Project Handover

## Overview
Go-SSTV is a cross-platform desktop SSTV application written in Go with a Fyne UI. The current codebase supports live TX composition, Martin 1 transmission, a working Martin 1 receive path, RX correction controls, and session-level TX/RX media management.

## Current Release Target
The current release target is `v0.2.0`.

This is the first release that includes both TX and RX workflows in the operator UI. It is still an early release and should be treated as an operator build, not a finished production application.

## Architecture

- Language and GUI: Go and Fyne v2.
- UI layer: [internal/ui/app.go](internal/ui/app.go).
- Workflow/controller layer: [internal/workflow/controller.go](internal/workflow/controller.go).
- Modem logic: [internal/modem](internal/modem).
- Audio capture and playback: [internal/audio](internal/audio).
- Image rendering/composition: [internal/rendering](internal/rendering).
- Persistence: user config under `$HOME/.gosstv/`, with built-in defaults embedded in code where appropriate.

## Current Feature Set

- TX WYSIWYG image composition.
- Variable-based message rendering.
- Drag-and-drop TX gallery.
- Martin 1 audio generation and playback.
- RX auto-detect and decode lifecycle.
- RX phase/skew correction controls.
- RX gallery for completed receives in the current session.
- Custom report text support, with built-in report defaults shipped in code and user overrides loaded from `$HOME/.gosstv/reports.json`.
- Optional CW ID after transmission.

## Persistence Model

- `$HOME/.gosstv/config.json`: user settings and station metadata.
- `$HOME/.gosstv/templates.json`: user templates.
- `$HOME/.gosstv/reports.json`: user-added report entries only.
- `$HOME/.gosstv/gallery/`: managed TX gallery images.

Built-in defaults that should ship with the app should live in the repository and, where practical, be embedded into the binary. User files override or extend those defaults and should remain user-specific.

## Known Boundaries

- Martin 1 is the only complete TX/RX modem path right now.
- Scottie 1 and Robot 36 are not yet complete modem implementations.
- The UI is now operator-usable, but release polish, packaging, and cross-platform validation still need more work.

## Next Work

The most useful next steps are:

1. Improve release packaging and cross-platform validation for macOS, Linux, and Windows.
2. Expand report/template management UX so operators can explicitly manage presets instead of relying on implicit save points.
3. Tighten RX DSP robustness, especially around signal loss, sync reacquisition, and mode detection.
4. Add complete Scottie 1 and Robot 36 modem support.

