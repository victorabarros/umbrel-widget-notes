IMAGE ?= widget-notes:dev
GO_IMAGE ?= golang:1.23-alpine
DATA_DIR ?= $(CURDIR)/.data
PORT ?= 8080
DOCKER ?= docker

.PHONY: run test lint build smoke

build:
	$(DOCKER) build -t $(IMAGE) .

run: build
	mkdir -p $(DATA_DIR)
	$(DOCKER) run --rm --name widget-notes-dev -p $(PORT):8080 \
		-v $(DATA_DIR):/data \
		-e DATA_DIR=/data \
		-e PORT=8080 \
		$(IMAGE)

test:
	$(DOCKER) run --rm -v $(CURDIR):/src -w /src $(GO_IMAGE) go test ./src

lint:
	$(DOCKER) run --rm -v $(CURDIR):/src -w /src $(GO_IMAGE) sh -c '\
		unformatted=$$(gofmt -l src); \
		if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi; \
		go vet ./src'
	@test -f umbrel-app-store.yml
	@test -f widget-notes-app/umbrel-app.yml
	@test -f widget-notes-app/docker-compose.yml
	@test ! -f src/umbrel-app.yml
	@grep -q 'id: "widget-notes"' umbrel-app-store.yml
	@grep -q 'id: widget-notes-app' widget-notes-app/umbrel-app.yml
	@grep -q 'endpoint: "server:8080/widgets/pinned"' widget-notes-app/umbrel-app.yml
	@if grep -R --include='docker-compose.yml' -n 'ports:' widget-notes-app; then echo "widget/web ports must not be published"; exit 1; fi

smoke: build
	mkdir -p $(DATA_DIR)
	-$(DOCKER) rm -f widget-notes-smoke >/dev/null 2>&1
	$(DOCKER) run -d --name widget-notes-smoke -p $(PORT):8080 \
		-v $(DATA_DIR):/data \
		-e DATA_DIR=/data \
		$(IMAGE)
	@for i in 1 2 3 4 5 6 7 8 9 10; do \
		if curl -fsS http://127.0.0.1:$(PORT)/healthz >/dev/null; then break; fi; \
		sleep 1; \
	done
	curl -fsS http://127.0.0.1:$(PORT)/widgets/pinned
	@echo
	$(DOCKER) rm -f widget-notes-smoke
