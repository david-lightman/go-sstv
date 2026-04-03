# Go-SSTV: Project Handover & Architecture Document

## 1. Project Overview
Go-SSTV is a cross-platform desktop application written in Go, designed for Ham radio operators to format, sequence, and eventually transmit/receive Slow-Scan Television (SSTV) images. 

The project is divided into two phases:
*   **Phase 1 (Current Focus):** Image formatting, text overlay, variable templating, thumbnail gallery management, and transmission sequencing state-machine. (Audio modem is mocked).
*   **Phase 2 (Future Focus):** Audio modulation/demodulation (Modem Interface) and OCR parsing of incoming RX images.

## 2. Current State (Tag: v0.1.0)
The foundational backend and basic UI are complete and wired together. 
*   **Language/GUI:** Go 1.21+, utilizing the **Fyne (v2)** toolkit for a native, cross-platform GUI.
*   **Architecture:** Service-Oriented MVC.
*   **Completed Packages:**
    *   `internal/image/service.go`: Manages loading and storing `image.Image` objects in memory.
    *   `internal/message/service.go`: Manages string templates and tracks message queue history.
    *   `internal/rendering/engine.go`: Uses `freetype` to draw text onto standard Go images.
    *   `internal/workflow/controller.go`: Coordinates services to generate final images.
    *   `internal/ui/app.go`: Fyne application with a split layout (TX Display, RX Display, Control Panel, and Message Queue history list).
    *   `cmd/main.go`: Main entry point handling dependency injection.

## 3. UI Design & Workflow Vision
The UI features a split layout:
*   **Top Panel (Grid):**
    *   **TX Display:** Shows the image currently staged for transmission.
    *   **RX Display:** Shows the incoming image (mocked in Phase 1).
    *   **Control Panel:** Contains inputs for Remote Station, Signal Report, and "Generate/Transmit" actions.
*   **Bottom Panel:** A visual queue/gallery for images and message history.

**The Desired Workflow:**
1. User maintains persistent config variables (`$STATION`, `$LOCATION`, `$GRID`).
2. User sets dynamic variables in the UI (`$RSTATION`, `$RPT`). 
3. User selects a base image (via a thumbnail gallery) to load into the TX Display.
4. User selects/queues a message template (e.g., `$RSTATION de $STATION`).
5. The software dynamically replaces variables and overlays the text on the TX Display. *Crucial rule: If `$RSTATION` is empty, the literal string "$RSTATION" is drawn as a visual TODO placeholder.*
6. User clicks "Transmit." The TX window is locked (state machine switches to TX mode) simulating modulation time.
7. Upon completion, the software stages the next queued message onto the same (or next) image automatically.

## 4. Q&A / Architecture Decisions Captured
*   **Q:** What happens if there are more messages than images in the queue?
    *   **A:** The software reuses the image currently in the TX Display and superimposes the next message onto it.
*   **Q:** How are variables handled?
    *   **A:** A `VariableRegistry` in the Workflow Controller. Config variables are loaded at startup. UI variables are updated via Fyne widget `OnChanged` callbacks.
*   **Q:** Can the user edit the TX image during transmission?
    *   **A:** No. The software uses a State Machine (`IDLE`, `TX`, `RX`). During `TX`, the transmission window/controls are locked.
*   **Q:** How does RX work in Phase 1?
    *   **A:** It is stubbed. A manual input will mock the future OCR functionality that auto-populates `$RSTATION`.

## 5. Next Steps for the LLM
The LLM picking up this project should immediately begin implementing **Phase 1.5 (The Variable & Configuration System)**.

**Step 1: Implement Persistence**
Create `internal/config/service.go` to load/save a `config.json` file containing the user's permanent variables (`Callsign`, `Location`, `Grid`).

**Step 2: Implement Variable Parser**
Update `internal/workflow/controller.go` to include a `map[string]string` registry. Implement a `ParseTemplate(string) string` method that replaces `$STATION`, `$RPT`, etc., with their map values before passing the string to the Rendering Engine.

**Step 3: Update the UI Controls**
In `internal/ui/app.go`, add a `widget.NewEntry` for Remote Station (`$RSTATION`) and a `widget.NewSelect` for Signal Report (`$RPT`). Link their `OnChanged` events to update the Workflow Controller's variable registry. Update the core render loop to use this new dynamic parsing.

