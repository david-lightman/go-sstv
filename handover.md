# Go-SSTV: Project Handover & Architecture Document

## 1. Project Overview
Go-SSTV is a cross-platform desktop application written in Go, designed for Ham radio operators to format, sequence, and eventually transmit/receive Slow-Scan Television (SSTV) images. 

## 2. Current State (Tag: v1.0.0-rc1) - Phase 1 MVP Complete
The application is fully functional as a WYSIWYG image formatter and transmission sequencer. 
*   **Language/GUI:** Go 1.21+, Fyne (v2) toolkit.
*   **Architecture:** MVC with continuous real-time rendering.
*   **Key Features Implemented:**
    *   **Drag & Drop Gallery:** Loads, formats (BiLinear letterboxing to 320x256), and saves image paths to `~/.gosstv/config.json`.
    *   **Live Preview Stack:** Changes to text size, color, background boxes, and 9-point anchoring apply instantly in the UI.
    *   **Variable Parsing:** Supports `$STATION`, `$LOCATION`, `$GRID`, `$NAME`, `$MSG`, `$PWR`, `$RIG`, `$ANTENNA`, `$WX`, `$SITE`, `$EMAIL`, and `$RPT`.
    *   **Template CRUD:** Messages and custom Signal Reports are saved automatically to `config.json` and `templates.json`.
    *   **State Machine:** Pressing TRANSMIT (`Cmd+Enter`) disables inputs, burns the text into the image, and runs a 10-second background goroutine with OS-level notifications and an ABORT fallback.

## 3. Next Steps: Phase 2 (Audio Modulation)
The immediate next step is to replace the 10-second `time.After` sleep simulation inside `toggleTransmitState()` with an actual Audio Modem backend. 

### Audio Implementation Requirements:
*   The Go standard library lacks audio device manipulation. 
*   The first goal is to generate raw PCM audio data representing an SSTV signal (e.g., Martin 1) from the `txFinalImage` object.
*   The second goal is to play that PCM audio over the OS default audio device.
*   *Recommended libraries to evaluate:* `github.com/gordonklaus/portaudio` (requires CGO) or `github.com/ebitengine/oto/v3` (pure Go).

**When resuming, the LLM should begin by proposing an architecture for the `ModemInterface` and the mathematical approach to converting pixel luminance to frequency tones for the Martin 1 specification.**

