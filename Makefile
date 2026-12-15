.PHONY: fmt vet test test-race bench check

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test -v ./...

test-race:
	go test -race ./...

bench:
	go test -bench=. -benchmem ./...

check: vet test test-race
