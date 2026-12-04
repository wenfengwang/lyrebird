GO ?= go
DOCKER ?= docker

.PHONY: test build docker-build demo-gh demo-paths demo-remote-container

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/lyre

docker-build:
	$(DOCKER) build -t lyrebird:prototype .

demo-gh:
	GO=$(GO) ./scripts/demo-gh-fixture.sh

demo-paths:
	GO=$(GO) ./scripts/demo-paths-fixture.sh

demo-remote-container:
	DOCKER=$(DOCKER) ./scripts/demo-remote-container.sh
