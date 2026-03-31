# basic info

APP_NAME := devops-serviceaccount
PKG_NAME := serviceaccount
DEBUG_DIR := debug
COVER_FILE := coverage.out

#  Makefile for common commands
.PHONY: all fmt build run test cover bench escape clean

all: fmt build test bench

fmt:
	go fmt ./...

mod: 
	go mod download && go mod tidy && go mod verify

build: fmt
	CGO_ENABLED=0 go build -ldflags "-s -w -buildid=" -o ./bin/$(APP_NAME)

# 1. run basic function
run: fmt
	go run .

# 2. unit test
test:
	go test -v -cover -coverprofile=$(DEBUG_DIR)/$(COVER_FILE) ./...

cover: test
	go tool cover -html=$(COVER_FILE)

# 3. benchmark
allbench:
	go test -bench=. -benchmem -run=none ./...

calcbench:
	go test -bench=Calc -benchmem -run=none ./$(PKG_NAME)/... -memprofile=$(DEBUG_DIR)/calc_mem.pprof

filterbench:
	go test -bench=FilterList_ -benchmem -run=none ./$(PKG_NAME)/... -memprofile=$(DEBUG_DIR)/filter_mem.pprof

streambench:
	go test -bench=FilterListStream -benchmem -run=none ./$(PKG_NAME)/... -memprofile=$(DEBUG_DIR)/stream_mem.pprof

# 4. heap escape analysis
escape:
	go build -gcflags="-m -l" ./... 2>&1 | grep "escapes to heap"

clean:
	rm -f ./bin/$(APP_NAME) $(DEBUG_DIR)/$(COVER_FILE)