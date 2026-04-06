IMAGE         ?= 01cloud-payments
BRANCH        := $(shell git rev-parse --abbrev-ref HEAD)
HASH          := $(shell git rev-parse --short HEAD)
SUFFIX        ?= -$(subst /,-,$(BRANCH))
VERSION       := 0.1
DIRNAME       := $(shell basename $(CURDIR))
PARENTDIRNAME := $(shell basename $(shell dirname $(CURDIR)))

.PHONY: help all ci unit-test unit-test-coverage test-dev run-dev mock-dev format fmtcheck vet lint qa deps clean nuke build docker-build

help:
	@echo ""
	@echo "The following commands are available:"
	@echo ""
	@echo "    make ci               : Run the local CI checks"
	@echo "    make qa               : Alias for CI checks"
	@echo "    make unit-test        : Run tests in Docker"
	@echo "    make unit-test-coverage: Export Docker coverage output"
	@echo "    make test-dev         : Run tests on the host machine"
	@echo "    make run-dev          : Start the API locally"
	@echo ""
	@echo "    make format           : Format the source code"
	@echo "    make fmtcheck         : Check if the source code has been formatted"
	@echo "    make vet              : Check for suspicious constructs"
	@echo "    make lint             : Check for style errors"
	@echo ""
	@echo "    make deps             : Download Go dependencies"
	@echo "    make clean            : Remove build artifacts"
	@echo "    make nuke             : Delete intermediate files"
	@echo "    make build            : Build the server binary locally"
	@echo "    make docker-build     : Build the runtime Docker image"
	@echo ""

unit-test:
	@docker build . --target test

unit-test-coverage:
	@docker build . --target test-coverage \
	--output coverage/
	cat coverage/cover.out

lint:
	@docker build . --target lint

.PHONY: test-dev
test-dev:
	go test ./... -cover -v

.PHONY: run-dev
run-dev:
	go run cmd/server/main.go

mock-dev:
	mockgen -package mockdb -destination  ./internal/controllers/mock/mock.go -source=internal/models/store.go

all: help

format:
	@find ./ -type f -name "*.go" -exec gofmt -w {} \;

fmtcheck:
	@mkdir -p target
	@find ./ -type f -name "*.go" -exec gofmt -d {} \; | tee target/format.diff
	@test ! -s target/format.diff || { echo "ERROR: the source code has not been formatted - please use 'make format' or 'gofmt'"; exit 1; }

vet:
	GOPATH=$(GOPATH) go vet ./...

ci: fmtcheck test-dev vet lint

qa: ci

deps:
	go mod download

clean:
	GOPATH=$(GOPATH) go clean ./...

nuke:
	rm -rf ./target
	GOPATH=$(GOPATH) go clean -i ./...

build:
	go build -o bin/01cloud-payments ./cmd/server/main.go

docker-build:
	@echo ">> building $(IMAGE):$(HASH)"
	@docker build -t "$(IMAGE):$(HASH)" -t "$(IMAGE):latest" .
