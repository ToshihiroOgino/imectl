LDFLAGS := -s -w
BUILD := go build -trimpath -ldflags "$(LDFLAGS)"

PORTABLE := $(addprefix release-,linux-amd64 linux-arm64 windows-amd64 windows-arm64)
DARWIN := $(addprefix release-,darwin-amd64 darwin-arm64)

.PHONY: build run test test-nvim release release-darwin $(PORTABLE) $(DARWIN)

build:
	$(BUILD) -o bin/ .

run:
	go run . $(ARGS)

test:
	go test ./...

test-nvim:
	nvim --clean --headless -l tests/nvim.lua

release: $(PORTABLE)

release-darwin: $(DARWIN)

$(PORTABLE): export CGO_ENABLED := 0
$(DARWIN): export CGO_ENABLED := 1

$(PORTABLE) $(DARWIN): export GOOS = $(word 1,$(subst -, ,$*))
$(PORTABLE) $(DARWIN): export GOARCH = $(word 2,$(subst -, ,$*))
$(PORTABLE) $(DARWIN): release-%:
	$(BUILD) -o bin/release/imectl-$*$(if $(filter windows,$(GOOS)),.exe) .
