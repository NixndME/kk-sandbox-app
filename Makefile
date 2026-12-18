.PHONY: build test race vet fmt clean

build:
	go build -o bin/kk-sandbox-app .

test:
	go test -count=1 ./...

race:
	go test -race -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin/
