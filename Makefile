GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

ifeq ($(GOOS),darwin)
	EXT := .dylib
else ifeq ($(GOOS),windows)
	EXT := .dll
else
	EXT := .so
endif

PLUGIN_ID := agarmor-normalizer
OUT_DIR := dist/plugins/$(GOOS)/$(GOARCH)
OUT_FILE := $(OUT_DIR)/$(PLUGIN_ID)$(EXT)
CPA_PLUGIN_DIR ?= $(HOME)/.cli-proxy-api/plugins/$(GOOS)/$(GOARCH)

.PHONY: all build test install clean

all: build

build:
	mkdir -p $(OUT_DIR)
	CGO_ENABLED=1 \
	go build -trimpath -ldflags="-s -w" -buildmode=c-shared -o $(OUT_FILE) .

test:
	CGO_ENABLED=1 \
	go vet ./... && go test -v ./...

install: build
	mkdir -p "$(CPA_PLUGIN_DIR)"
	cp -f $(OUT_FILE) "$(CPA_PLUGIN_DIR)/$(PLUGIN_ID)$(EXT)"

clean:
	rm -rf dist *.dylib *.so *.dll *.h
