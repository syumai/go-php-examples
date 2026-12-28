PORT ?= 8080

.PHONY: run test prepare

run: prepare
	go run ./cmd/local -port $(PORT)

test: prepare
	go test -count=1 ./...

prepare:
	sh scripts/prepare.sh --sqlite
