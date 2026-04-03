# Go-SSTV: Project Handover & Architecture Document

## 1. Project Overview
Go-SSTV is a cross-platform desktop application written in Go, designed for Ham radio operators to format, sequence, and eventually transmit/receive Slow-Scan Television (SSTV) images. 

The project is divided into two phases:
*   **Phase 1 (Completed):** Image formatting, text overlay, variable templating, thumbnail gallery management, and transmission sequencing state-machine. (Audio modem is mocked).
*   **Phase 2 (Future Focus):** Audio modulation/demodulation (Modem Interface) and OCR parsing of incoming RX images.

## 2. Current State (Tag: v1.0.0) - Phase 1 MVP Complete
The application is fully functional as a WYSIWYG image formatter and transmission sequencer. 

### Tech Stack & Architecture
*   **Language/GUI:** Go 1.21+, Fyne (v2) toolkit.
*   **Architecture:** Service-Oriented MVC with continuous real-time rendering (WYSIWYG).
*   **Persistence:** All state is saved to `~/.gosstv/`. 
    *   `config.json`: Stores Station Variables, Theme, Font Settings, and Gallery paths.
    *   `templates.json`: Stores user-created message templates.
    *   `reports.json`: Stores custom Signal Report options.
    *   `gallery/`: A managed directory where imported images are copied for safety.

### Key Features Implemented
*   **Drag & Drop Gallery:** Users can drop images onto the window. Images are copied to the managed folder, resized/letterboxed (BiLinear) to fit the SSTV mode (e.g., 320x256), and saved to config.
*   **Live WYSIWYG Preview:** The backend `Rendering Engine` draws the exact, final composite image in real-time. Changes to text size, color, background boxes, and 9-point anchoring apply instantly.
*   **Variable Parsing:** The `Workflow Controller` parses `$STATION`, `$LOCATION`, `$GRID`, `$NAME`, `$MSG`, `$PWR`, `$RIG`, `$ANTENNA`/`$STICK`, `$WX`, `$SITE`, `$EMAIL`, and `$RPT` dynamically into the text.
*   **State Machine:** Pressing TRANSMIT (`Cmd+Enter`) disables inputs, displays the final image, and runs a 10-second background goroutine simulating modulation time, complete with OS notifications and an ABORT fallback.
*   **Hotkeys:** Full keyboard navigation (`Cmd+Enter` to TX, `Cmd+P` to move text, `Cmd+B` to toggle background, `Cmd++/-` for font size, `Cmd+Backspace/D` to clear image).

## 3. Next Steps: Phase 2 (Audio Modulation)
The immediate next step is to replace the 10-second `time.After` sleep simulation inside `toggleTransmitState()` (in `internal/ui/app.go`) with an actual Audio Modem backend. 

### Audio Implementation Requirements
*   The first goal is to generate raw PCM audio data representing an SSTV signal from the `txFinalImage` object in memory.
*   **Initial Mode:** Implement the mathematical model for **Martin 1** first to test the audio engine.
*   **Playback:** Play that PCM audio over the OS default audio device.
*   *Recommended libraries to evaluate:* `github.com/gordonklaus/portaudio` (requires CGO) or `github.com/ebitengine/oto/v3` (pure Go).

**When resuming, the LLM should begin by proposing an architecture for the `ModemInterface` and the mathematical approach to converting pixel luminance to frequency tones for the Martin 1 specification.**

