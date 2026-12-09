.PHONY: check
check:
	python3 scripts/generate.py --check
	test -z "$$(gofmt -l main.go internal)"
	terraform fmt -check -recursive examples
	go vet ./...
	go test ./...
	python3 tests/lifecycle.py
