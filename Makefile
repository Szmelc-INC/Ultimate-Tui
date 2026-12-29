BINARY := ultui
PKG    := ./...
EXAMPLE ?= examples/dashboard.json

PREFIX  ?= $(HOME)/.local
APPDIR   = $(PREFIX)/share/applications
ICONDIR  = $(PREFIX)/share/icons/hicolor
# The file name matches the launcher Szmelc Core writes per user.
LAUNCHER = szmelc-ultui.desktop
# DESKTOP=1 makes `make install` also put a shortcut on the desktop.
DESKTOP ?=

.PHONY: build install desktop-shortcut test race test-one vet fmt tidy run validate render config compiled clean

build: ## compile the ultui runtime into bin/
	go build -o bin/$(BINARY) .

install: build ## install the program, icon and menu entry into PREFIX (DESKTOP=1: desktop shortcut too)
	install -Dm755 bin/$(BINARY) "$(PREFIX)/bin/$(BINARY)"
	install -Dm644 packaging/desktop/$(LAUNCHER) "$(APPDIR)/$(LAUNCHER)"
	install -Dm644 packaging/desktop/szmelc-ultui.svg "$(ICONDIR)/scalable/apps/szmelc-ultui.svg"
	for s in 256 128 64 32; do install -Dm644 packaging/desktop/szmelc-ultui-$$s.png "$(ICONDIR)/$${s}x$$s/apps/szmelc-ultui.png" || exit 1; done
	@if [ "$(DESKTOP)" = 1 ]; then $(MAKE) --no-print-directory desktop-shortcut; fi

desktop-shortcut: ## put a shortcut on the desktop (keeps a file that is already there)
	@dir=$$(xdg-user-dir DESKTOP 2>/dev/null); f="$${dir:-$$HOME/Desktop}/$(LAUNCHER)"; \
	if [ -e "$$f" ] || [ -L "$$f" ]; then echo "kept existing $$f"; \
	else install -Dm755 packaging/desktop/$(LAUNCHER) "$$f" && echo "shortcut: $$f"; fi

test: ## run the whole test suite
	go test $(PKG)

race: ## run the suite under the race detector (shell widget uses goroutines)
	go test -race $(PKG)

## run a single test: make test-one T=TestFocusTraversalWraps
test-one:
	go test ./... -run '$(T)' -v

vet:
	go vet $(PKG)

fmt:
	gofmt -w .

tidy:
	go mod tidy

run: build ## run a config (make run EXAMPLE=examples/hello.json)
	./bin/$(BINARY) run $(EXAMPLE)

validate: build
	./bin/$(BINARY) validate $(EXAMPLE)

config: build ## show the global runner config path + effective settings
	./bin/$(BINARY) config

render: build ## print one headless frame (make render EXAMPLE=... SIZE=120x40 [THEME=gruvbox] [STYLE=double])
	./bin/$(BINARY) render $(EXAMPLE) $(or $(SIZE),100x30) $(if $(THEME),theme=$(THEME)) $(if $(STYLE),style=$(STYLE))

compiled: ## build the go:embed static-linked demo
	go build -o bin/baked ./examples/compiled

clean:
	rm -rf bin
