PORT ?= 8080

.PHONY: run prepare test

run: prepare
	go run . -port $(PORT)

prepare:
	sh prepare.sh public

test:
	go test -count=1 ./...
