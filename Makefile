GO ?= go

.PHONY: test build demo-gh

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/lyre

demo-gh:
	GO=$(GO) ./scripts/demo-gh-fixture.sh
