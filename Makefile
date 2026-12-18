# Top-level entry point: every target runs the same target in each component (server/, clients/).
# CI calls only these targets (or a component's own), never a tool directly.
.PHONY: icons setup lint lint-repo format format-check typecheck test check smoke build image release-check release-publish clean

setup:
	$(MAKE) -C server setup

lint: lint-repo
	$(MAKE) -C server lint
	$(MAKE) -C clients lint

format:
	$(MAKE) -C server format
	$(MAKE) -C clients format

format-check:
	$(MAKE) -C server format-check
	$(MAKE) -C clients format-check

typecheck:
	$(MAKE) -C server typecheck

test:
	$(MAKE) -C server test
	$(MAKE) -C clients test

# shellcheck on the scripts, actionlint on the workflows
lint-repo:
	./scripts/lint-repo.sh

check: lint-repo
	$(MAKE) -C server check
	$(MAKE) -C clients check

# The server's Docker image, and the client binary against the real server.
smoke:
	$(MAKE) -C server smoke
	$(MAKE) -C clients smoke

# the icon files from assets/logo/*.svg
icons:
	$(MAKE) -C clients icons

build:
	$(MAKE) -C clients build-linux build-windows

image:
	$(MAKE) -C server image

# release: TAG=vX.Y.Z must match the server package version
release-check:
	./scripts/release-check.sh "$(TAG)"

# GitHub release from the annotated tag's message, with the files in ASSETS_DIR (needs gh and GH_TOKEN)
release-publish:
	./scripts/release-publish.sh "$(TAG)" "$(ASSETS_DIR)"

clean:
	$(MAKE) -C server clean
	$(MAKE) -C clients clean
