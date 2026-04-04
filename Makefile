.PHONY: all mac clean

APP_NAME=go-sstv
APP_ID=com.davidlightman.gosstv
VERSION=0.2.1

all: mac

mac:
	@echo "Building for macOS natively..."
	@test -f Icon.png || cp final_output.png Icon.png
	@cp Icon.png cmd/Icon.png
	fyne package --os darwin --app-id $(APP_ID) --name $(APP_NAME)-mac --app-version $(VERSION) --icon Icon.png --src ./cmd
	@rm -f cmd/Icon.png
	@echo "macOS build complete! Check your root directory for $(APP_NAME)-mac.app"

clean:
	@echo "Cleaning up..."
	rm -rf fyne-cross/
	rm -f cmd/Icon.png
