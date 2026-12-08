# Glint. `make` lists what you can do.
#
#   make run                        play without installing
#   make install                    put Glint.app in /Applications (macOS)
#   make install APPDIR=~/Applications
#
# APPDIR:  where `install` puts the app, and where `uninstall` looks for it.
# TRASH:   where `uninstall` moves the app. Nothing is deleted outright.
# VERSION: shown in Finder and by `glint --version`.
APPDIR  ?= /Applications
TRASH   ?= $(HOME)/.Trash
VERSION ?= 1.0.0

GOFILES = $(shell find . -name '*.go' -not -path './.*') go.mod go.sum internal/level/journey.txt internal/ui/light.kage

.PHONY: help run build app install uninstall test e2e check levels screenshot art clean

help:
	@echo "make run          play Glint without installing it"
	@echo "make install      put Glint.app in $(APPDIR)  (macOS)"
	@echo "make uninstall    move it to the Trash; your progress is kept"
	@echo "make test         run the tests"
	@echo
	@echo "For development: build, app, e2e, check, levels, screenshot, art, clean"

run: build/glint
	./build/glint

build: build/glint

build/glint: $(GOFILES)
	@command -v go >/dev/null || { echo "Glint needs Go to build. Get it from https://go.dev/dl or run: brew install go"; exit 1; }
	@mkdir -p build
	go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o $@ .

# Build Glint.app: the program, its icon in every size, and a local signature.
app: build/glint
	@[ "$$(uname)" = Darwin ] || { echo "Glint.app is for macOS. On Linux, use: make run"; exit 1; }
	@mkdir -p build/Glint.app/Contents/MacOS build/Glint.app/Contents/Resources build/glint.iconset
	@for s in 16 32 128 256 512; do \
		sips -z $$s $$s assets/icon.png --out build/glint.iconset/icon_$${s}x$${s}.png >/dev/null && \
		sips -z $$((s*2)) $$((s*2)) assets/icon.png --out build/glint.iconset/icon_$${s}x$${s}@2x.png >/dev/null || exit 1; \
	done
	@iconutil -c icns build/glint.iconset -o build/Glint.app/Contents/Resources/glint.icns
	@cp build/glint build/Glint.app/Contents/MacOS/glint
	@sed 's/@VERSION@/$(VERSION)/g' packaging/Info.plist > build/Glint.app/Contents/Info.plist
	@codesign --force --sign - build/Glint.app
	@echo "Built build/Glint.app"

# Safe to run again: it updates the installed app and leaves progress alone.
install: app
	@mkdir -p "$(APPDIR)"
	@ditto build/Glint.app "$(APPDIR)/Glint.app"
	@echo "Installed. Open Glint from $(APPDIR) or with Spotlight."

uninstall:
	@[ -d "$(APPDIR)/Glint.app" ] || { echo "Glint isn't in $(APPDIR)."; exit 1; }
	@mv "$(APPDIR)/Glint.app" "$(TRASH)/Glint $$(date +%Y-%m-%d-%H%M%S).app"
	@echo "Moved Glint to the Trash."
	@echo "Your progress is still in ~/Library/Application Support/Glint. Delete that folder to forget it."

# No window, no sound and no real progress file: the tests use temporary ones.
test:
	go test ./...

# Start the finished program without a window and play it with real clicks and
# keys. The display must be awake.
e2e:
	go run ./tools/e2e

# What to run before a commit.
check:
	@test -z "$$(gofmt -l .)" || { echo "These files need gofmt:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -race ./...
	go run ./tools/levelgen | diff -q - internal/level/journey.txt

# Generate the journey's levels again after changing tools/levelgen.
levels:
	@mkdir -p build
	go run ./tools/levelgen > build/journey.txt
	cp build/journey.txt internal/level/journey.txt

# Play the real game without a window and save the README's pictures. The
# display must be awake.
screenshot:
	go run ./tools/shot -out assets title playing win journey help-colours lesson

# Paint the icon, the banner and the social preview.
art:
	go run ./tools/shot -out assets -art

clean:
	rm -rf build
