# 1brc-go

A parallel Go implementation of the [One Billion Row Challenge](https://github.com/gunnarmorling/1brc).

## Run

With Go 1.27.4, build the SIMD processor and run it on `data/measurements.txt`.

```sh
make build-simd
./bin/process-simd -workers 10
```

The equivalent Go build command is `GOEXPERIMENT=simd go build -o ./bin/process-simd ./cmd/process`.
It selects NEON on ARM64 and checks for AVX2 at runtime on AMD64. Other targets
and AMD64 CPUs without AVX2 use the portable scanner. To build the portable
processor directly, run `make build` and use `./bin/process`.

Both binaries accept `-input`, `-output`, and `-workers`. By default they use
all available CPUs and write the sorted `{station=min/mean/max}` results to
`data/output.txt`.

To generate a new billion-row input, run the generator from the repository root.
It writes to `data/measurements.txt`.

```sh
make create-measurements NUM=1_000_000_000
```

## Test and benchmark

```sh
make test
make vet
go test . -run '^$' -bench BenchmarkProcessMeasurements -benchmem
GOEXPERIMENT=simd go test . -run '^$' -bench BenchmarkProcessMeasurements -benchmem
```

## Repository layout

The module root is the Go package `brc` (import path `"brc-go"`). The
processor command calls `brc.ProcessFile(inputPath, outputPath, workers)`.
The layout follows Groupcache's pattern of a root library with focused
supporting packages and tests beside each implementation. [Groupcache](https://github.com/golang/groupcache)

| Location | Responsibility |
| --- | --- |
| [Root package](brc.go) | File partitioning, worker coordination, portable and SIMD parsing, sorted output |
| [internal/station](internal/station) | Station hashing, key ownership, and per-station statistics |
| [internal/generator](internal/generator) | Station sampling, measurement generation, and batch writing |
| [cmd/process](cmd/process) and [cmd/create-measurements](cmd/create-measurements) | Command-line arguments, defaults, and exit handling |
| [docs](docs/performance.md) | Benchmarks, CPU profiles, and implementation history |

## Processing

Each worker reads a line-aligned file section and maintains its own station
table. The SIMD parser locates semicolons and newlines in 64-byte blocks.
Both parsers validate temperatures, aggregate in integer tenths, and preserve
station names across read boundaries. The table compares names up to 16 bytes
using two machine words and the length. Longer names receive a full byte
comparison when those checks match.

Explore the billion-row CPU profiles in the interactive flamegraphs. Click a
frame to zoom or search by function name.
[Portable flamegraph](docs/profiles/portable-flamegraph.html) · [SIMD flamegraph](docs/profiles/simd-flamegraph.html) · [Performance notes and raw profiles](docs/performance.md#full-file-cpu-profiles)
