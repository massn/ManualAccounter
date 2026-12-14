-include config.mk
DATA_DIR ?= data

.PHONY: build serve data-clone data-pull data-push

build:
	go build -o main .

serve: build
	./main serve -data $(DATA_DIR)

data-clone:
	@test -n "$(DATA_REPO_URL)" || (echo "DATA_REPO_URL is not set. Copy config.mk.example to config.mk." && exit 1)
	git clone $(DATA_REPO_URL) $(DATA_DIR)

data-pull:
	git -C $(DATA_DIR) pull --ff-only

data-push:
	git -C $(DATA_DIR) add -A
	git -C $(DATA_DIR) diff --cached --quiet || git -C $(DATA_DIR) commit -m "update: $$(date +%Y-%m-%d)"
	git -C $(DATA_DIR) push
