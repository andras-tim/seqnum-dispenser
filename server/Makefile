# Server component: Python package + static web UI. Every tool runs through a target here.
.PHONY: dev-up dev-down setup lint format format-check typecheck test web-lint web-format web-format-check web-test check image image-push smoke clean

PYTHON ?= python3.14
VENV := .venv
BIN := $(VENV)/bin
WEB := src/seqnum_dispenser/static
NPM_BIN := node_modules/.bin
IMAGE ?= seqnum-dispenser-server:dev
PY_SRC := src tests

setup: $(BIN)/pytest node_modules

$(BIN)/pytest: pyproject.toml
	$(PYTHON) -m venv $(VENV)
	$(BIN)/pip install -q --upgrade pip
	$(BIN)/pip install -q -e '.[dev]'
	touch $@

node_modules: package.json
	npm install --no-audit --no-fund
	touch $@

lint: setup web-lint
	$(BIN)/ruff check $(PY_SRC)

format: setup web-format
	$(BIN)/ruff check --fix --select I $(PY_SRC)
	$(BIN)/black $(PY_SRC)

format-check: setup web-format-check
	$(BIN)/black --check $(PY_SRC)

typecheck: setup
	$(BIN)/ty check

test: setup web-test
	$(BIN)/pytest -q

web-lint: node_modules
	$(NPM_BIN)/eslint .
	$(NPM_BIN)/html-validate $(WEB)/*.html

web-format: node_modules
	$(NPM_BIN)/prettier --write $(WEB) web-tests eslint.config.js

web-format-check: node_modules
	$(NPM_BIN)/prettier --check $(WEB) web-tests eslint.config.js

web-test:
	node --test "web-tests/*.test.js"

check: lint format-check typecheck test

image:
	docker build -t $(IMAGE) .

# release: IMAGE_REPO=ghcr.io/<owner>/<repo>/server TAG=vX.Y.Z -> :X.Y.Z and :latest
image-push:
	test -n "$(IMAGE_REPO)" && test -n "$(TAG)"
	docker build -t "$(IMAGE_REPO):$(TAG:v%=%)" -t "$(IMAGE_REPO):latest" \
		--label org.opencontainers.image.version="$(TAG:v%=%)" .
	docker push "$(IMAGE_REPO):$(TAG:v%=%)"
	docker push "$(IMAGE_REPO):latest"

# The built image answers on /api/health and issues a number.
smoke: image
	./scripts/smoke-image.sh $(IMAGE)

# A local test server at http://127.0.0.1:$(DEV_PORT)/seqnum/, its data on the seqnum-dev volume.
DEV_PORT ?= 8086
dev-up: image
	docker rm -f seqnum-dev >/dev/null 2>&1 || true
	docker run -d --name seqnum-dev -p 127.0.0.1:$(DEV_PORT):8000 -v seqnum-dev:/data --read-only --tmpfs /tmp \
		-e TZ=Europe/Budapest -e SEQNUM_ROOT_PATH=/seqnum $(IMAGE)
	@echo "http://127.0.0.1:$(DEV_PORT)/seqnum/"

dev-down:
	docker rm -f seqnum-dev

clean:
	rm -rf $(VENV) node_modules .pytest_cache .ruff_cache src/*.egg-info
