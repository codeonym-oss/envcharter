VERSION ?= $(shell cat VERSION)
GO_BUILD = CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)"
PLATFORMS = linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64 windows-arm64

.PHONY: build test binaries vscode vsix jetbrains docs clean

build:
	$(GO_BUILD) -o bin/envcharter ./cmd/envcharter

test:
	go vet ./...
	go test -race ./...

binaries: $(PLATFORMS:%=dist/binaries/%)

# Always run: Go's own cache decides what to rebuild.
.PHONY: $(PLATFORMS:%=dist/binaries/%)
$(PLATFORMS:%=dist/binaries/%): dist/binaries/%:
	GOOS=$(word 1,$(subst -, ,$*)) GOARCH=$(word 2,$(subst -, ,$*)) $(GO_BUILD) \
		-o dist/binaries/envcharter-$*$(if $(findstring windows,$*),.exe) ./cmd/envcharter

# The extension for this machine.
vscode: build
	mkdir -p editors/vscode/bin dist
	cp bin/envcharter editors/vscode/bin/
	cd editors/vscode && pnpm install --frozen-lockfile && pnpm check && pnpm build && \
		pnpm vsce package --no-dependencies -o ../../dist/envcharter.vsix

# One extension per platform, each with that platform's program.
VSIX = linux-x64=linux-amd64 linux-arm64=linux-arm64 darwin-x64=darwin-amd64 \
	darwin-arm64=darwin-arm64 win32-x64=windows-amd64.exe win32-arm64=windows-arm64.exe
vsix: binaries
	cd editors/vscode && pnpm install --frozen-lockfile && pnpm check && pnpm build && \
	for pair in $(VSIX); do \
		target=$${pair%%=*}; file=$${pair#*=}; \
		rm -rf bin && mkdir bin && \
		cp ../../dist/binaries/envcharter-$$file bin/envcharter$$(case $$file in *.exe) echo .exe;; esac) && \
		pnpm vsce package --no-dependencies --target $$target -o ../../dist/envcharter-$$target.vsix || exit 1; \
	done; rm -rf bin

# IDEA_HOME=/opt/pycharm builds against an installed IDE.
jetbrains: binaries
	cd editors/jetbrains && ./gradlew $(if $(IDEA_HOME),-PideaHome=$(IDEA_HOME)) buildPlugin

# The docs site, in docs/_build/html.
docs:
	uv run --no-project --python 3.13 --with-requirements docs/requirements.txt \
		sphinx-build -W --keep-going -b dirhtml docs docs/_build/html

clean:
	rm -rf bin dist docs/_build editors/vscode/bin editors/vscode/dist editors/jetbrains/build
