.PHONY: prepare test

prepare:
	sh scripts/prepare.sh

test: prepare
	go test -count=1 ./...
