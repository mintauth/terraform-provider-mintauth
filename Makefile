.PHONY: fmt vet test build clean

GOWORK ?= off

fmt:
	gofmt -w .

vet:
	GOWORK=$(GOWORK) go vet ./...

test:
	GOWORK=$(GOWORK) go test ./... -count=1

build:
	GOWORK=$(GOWORK) go build -o bin/terraform-provider-mintauth .

clean:
	rm -rf bin
