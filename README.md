# Go-SSTV

Go-SSTV is a desktop application written in Go for Ham radio operators to format, sequence, and transmit Slow-Scan Television (SSTV) images. 

**DISCLAIMER: This software is currently in active development and is NOT ready for general use. While audio transmission (TX) and image formatting are working, the receiving (RX) demodulator has not yet been implemented.**

## Features

* WYSIWYG (What You See Is What You Get) image editor for SSTV composition.
* Drag-and-drop image gallery.
* Dynamic variable templating (e.g., $STATION, $GRID, $RPT).
* Automated Continuous Wave (CW) Morse code identification after transmission.
* Native audio DSP generation using phase accumulation.

## Supported Modems

Currently, the application supports the following modes:
* **Martin 1** (Transmit Only)

*(Note: Scottie 1 and Robot 36 are planned for future releases).*

## Keyboard Shortcuts

Go-SSTV is designed to be fully navigable via keyboard during a QSO. Use `Cmd` on macOS or `Ctrl` on Windows/Linux.

| Shortcut | Action |
|---|---|
| `Cmd/Ctrl + Enter` | Start / Abort Transmission |
| `Cmd/Ctrl + P` | Cycle text position (9-point anchoring) |
| `Cmd/Ctrl + B` | Toggle the dark background box behind text |
| `Cmd/Ctrl + Backspace` | Clear the active image (revert to blank background) |
| `Cmd/Ctrl + D` | Clear the active image (alternative hotkey) |
| `Cmd/Ctrl + Plus (+)` | Increase font size |
| `Cmd/Ctrl + Minus (-)` | Decrease font size |
| `Cmd/Ctrl + R` | Jump focus to the "Remote Station" input field |
| `Cmd/Ctrl + E` | Jump focus to the "Message Editor" input field |

## Build Instructions

This project uses the Fyne UI toolkit. To build the application for macOS natively, ensure you have Go installed and run:

```bash
make mac
