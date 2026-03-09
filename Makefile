.PHONY: help test build build-loglint run-loglint ci build-custom-gcl run-custom-gcl

GO ?= go
LOG_LINT_BIN ?= ./bin/loglint
CUSTOM_GCL_BIN ?= ./custom-gcl

help:
	@echo "Доступные цели:"
	@echo "  make test - запустить все тесты"
	@echo "  make build - собрать проект"
	@echo "  make build-loglint - собрать бинарник loglint"
	@echo "  make run-loglint - запустить loglint на ./..."
	@echo "  make ci - выполнить test + build + run-loglint"
	@echo "  make build-custom-gcl - собрать custom golangci-lint с plugin module"
	@echo "  make run-custom-gcl - запустить custom golangci-lint с golangci.example.yml"

test:
	$(GO) test ./...

build:
	$(GO) build ./...

build-loglint:
	mkdir -p ./bin
	$(GO) build -o $(LOG_LINT_BIN) ./cmd/loglint

run-loglint: build-loglint
	$(LOG_LINT_BIN) ./...

ci: test build run-loglint

build-custom-gcl:
	@command -v golangci-lint >/dev/null 2>&1 || (echo "golangci-lint не найден. Установите: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint custom

run-custom-gcl:
	@test -x $(CUSTOM_GCL_BIN) || (echo "Не найден бинарник $(CUSTOM_GCL_BIN). Сначала выполните: make build-custom-gcl" && exit 1)
	$(CUSTOM_GCL_BIN) run -c golangci.example.yml ./...
