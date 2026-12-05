NUM=1000000

tidy:
	go mod tidy
	
run:
	GOEXPERIMENT=simd go run ./cmd/process

create-measurements:
	GOEXPERIMENT=simd go run ./cmd/create-measurements $(NUM) $(WORKERS)

vet:
	GOEXPERIMENT=simd go vet ./...

test:
	GOEXPERIMENT=simd go test ./...

fix:
	GOEXPERIMENT=simd go fix ./...
