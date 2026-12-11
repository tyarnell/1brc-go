NUM ?= 1000000

.PHONY: build build-simd run create-measurements test vet tidy fix

build:
	GOEXPERIMENT=nosimd go build -o ./bin/process ./cmd/process

build-simd:
	GOEXPERIMENT=simd go build -o ./bin/process-simd ./cmd/process

run:
	GOEXPERIMENT=simd go run ./cmd/process

create-measurements:
	GOEXPERIMENT=simd go run ./cmd/create-measurements $(NUM) $(WORKERS)

vet:
	GOEXPERIMENT=nosimd go vet ./...
	GOEXPERIMENT=simd go vet ./...

test:
	GOEXPERIMENT=nosimd go test ./...
	GOEXPERIMENT=simd go test ./...

tidy:
	go mod tidy

fix:
	GOEXPERIMENT=simd go fix ./...

clean:
	rm -rf ./bin
