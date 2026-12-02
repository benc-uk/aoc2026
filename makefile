.PHONY: help day1 day2 clean fmt install-tools lint fix
.DEFAULT_GOAL := help
GOLANGCI_LINT := .dev/bin/golangci-lint

help: ## 💬 This help message
	@echo "\033[32m┌──────────────────────────────────────────┐"
	@echo "\033[32m│   🥂🎄🎁\033[31m  ADVENT OF CODE 2026  🎁🎄🥂\033[32m    │"
	@echo "\033[32m└──────────────────────────────────────────┘\n"
	@grep -E '^[1-9a-zA-Z_-]+:.*?## .*$$' $(firstword $(MAKEFILE_LIST)) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

day1: ## 📅 Day 1 - Run
	@go run aoc2026/day1

day2: ## 📅 Day 2 - Run
	@go run aoc2026/day2

clean: ## 🧹 Clean up
	@echo "Cleaning up"
	@rm -rf .dev/bin

$(GOLANGCI_LINT):
	@curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b ./.dev/bin

tools: $(GOLANGCI_LINT) ## 💽 Install dev tools local to repo

lint: tools ## 🔬 Run linting and formatting check
	@.dev/bin/golangci-lint run -c .dev/golangci.yaml

fix: tools ## ✨ Attempt linting and formatting fixes
	@.dev/bin/golangci-lint run -c .dev/golangci.yaml --fix