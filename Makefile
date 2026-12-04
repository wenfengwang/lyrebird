GO ?= go

.PHONY: test build demo-gh demo-paths

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/lyre

demo-gh:
	GO=$(GO) ./scripts/demo-gh-fixture.sh

demo-paths:
	GO=$(GO) ./scripts/demo-paths-fixture.sh
