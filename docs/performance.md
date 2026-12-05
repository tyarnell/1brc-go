# Performance and implementation history

## Processor builds

Go 1.27.4 exposes two experimental SIMD APIs under `GOEXPERIMENT=simd`.
The measurement generator uses the vector-width-independent `simd` package.
The processor uses `simd/archsimd` for the fixed-width byte comparisons and
mask extraction that differ between NEON and AVX2. Go sets the
`goexperiment.simd` build constraint when the experiment is enabled.
[Go's archsimd guide](https://go.dev/blog/archsimd) · [Go's portable SIMD guide](https://go.dev/blog/simd-experiment)

| Build | Processor path |
| --- | --- |
| Default | Portable eight-byte station scanner |
| `GOEXPERIMENT=simd` on ARM64 | Four 128-bit NEON loads per 64-byte block |
| `GOEXPERIMENT=simd` on AMD64 with AVX2 | Two 256-bit AVX2 loads per block |
| `GOEXPERIMENT=simd` on other targets or AMD64 without AVX2 | Portable scanner |

The SIMD parser compares each block with both delimiters and walks a 64-bit
mask in byte order. It carries the station and separator offsets across blocks.
A shared scalar path handles the final partial block, records spanning input
buffers, EOF without a newline, and error reporting. Both paths validate the
decimal point and digits before accumulating integer tenths.

The worker table hashes the first and last words of each station and mixes in
the interior of longer names. It stores both words alongside each owned key.
Together with the length, these words compare names up to 16 bytes exactly.
Longer names also receive a full byte comparison. Both parsers use the same
insertion, collision handling, and growth code. Caching the words increases
the initial slot array from 3 MiB to 4 MiB per worker on 64-bit targets.

### Apple M4 results

| Workload | Original processor | Portable build | SIMD build |
| --- | ---: | ---: | ---: |
| In-memory parser and table updates, one worker | 1,003 MB/s | 1,129 MB/s | 1,371 MB/s |
| 1 GiB input prefix, 10 workers | 0.262 s | 0.231 s | 0.202 s |
| 1 billion rows (15.82 GB), 10 workers | 4.75 s | 4.64 s | 4.57 s |

The measurements used Go 1.27.4 on macOS ARM64. The original binary came from
commit `4c73102` with the experiment enabled, which built its original scalar
parser on ARM64. All binaries were built before timing, and their execution
order rotated between trials. The table reports medians of six in-memory runs
(750 ms each), six file-prefix runs, and three full-file runs. The OS managed
the file cache. All three parsers allocated zero bytes per benchmark iteration
after populating the station table. For I/O context, a sequential `cat` of
the full file to `/dev/null` took a median 4.85 s across three runs.

The prefix ended at the first complete line at or after 1 GiB (67,860,613 rows).
All three binaries produced byte-identical results on both inputs. The full
file's output SHA-256 was
`0f261312acf740b9e1fe628139ef68f2f891fbc801b428aaf7bb46dd77491446`.
The AVX2 path and its CPU fallback also passed the test suite under Rosetta.
The timings above are native ARM64 measurements.

### Full-file CPU profiles

Each build processed the same billion-row input once on the Apple M4 with
10 workers. The two runs produced byte-identical results. Go's CPU profiler
sampled the complete processor run, including file reads, parsing, aggregation,
the final merge and output. The capture binaries used a Go build overlay that
started `runtime/pprof` after flag parsing and stopped it on exit.
The archived symbols and source paths reflect the layout before the processor
moved to the repository root. Use these files to follow a sampled call stack
in the current tree.

| Archived frame | Current implementation |
| --- | --- |
| `main.processChunk` | [Buffered chunk processing](../chunks.go) |
| `main.processScalar`, `main.scanStation` | [Portable parser](../parser.go) |
| `main.processMeasurements`, `main.delimiterMask` in the ARM64 SIMD profile | [SIMD parser](../parser_simd.go) and [NEON delimiter mask](../mask_arm64.go) |
| `main.decodeField`, `main.readTemperature` | [Temperature decoding](../temperature.go) |
| `main.(*HashTable).find`, `main.(*HashTable).addMeasurement` | [Station table](../internal/station/table.go), now `(*Table).find` and `(*Table).Add` |

| Profile measurement | Portable | ARM64 SIMD |
| --- | ---: | ---: |
| Profile duration | 4.82 s | 4.71 s |
| Sampled CPU across all threads | 23.09 s | 17.90 s |
| `processMeasurements`, including callees | 16.66 s | 12.31 s |
| `(*HashTable).find`, self | 4.32 s | 3.78 s |
| `syscall.rawsyscalln`, self | 5.96 s | 5.23 s |

The SIMD run used 5.19 fewer sampled CPU seconds (22.5%). The parser and
its callees accounted for 4.35 seconds of that difference. Table lookups
remained the largest application function by self CPU time in the SIMD run.
Sampled CPU adds up across workers. The repeated unprofiled runs above give
the elapsed-time comparison.

| Build | Interactive flame graph | Preview | Raw CPU profile |
| --- | --- | --- | --- |
| Portable | [Open HTML](profiles/portable-flamegraph.html) | [View PNG](profiles/portable-flamegraph.png) | [Download pprof](profiles/portable-cpu.pprof) |
| ARM64 SIMD | [Open HTML](profiles/simd-flamegraph.html) | [View PNG](profiles/simd-flamegraph.png) | [Download pprof](profiles/simd-cpu.pprof) |

Download the HTML and open it locally to zoom into a call stack or search
for a function. Matching functions have the same color in both graphs. To
compare cumulative function times directly, run these commands from the
repository root with Go's pprof tool.

```sh
go tool pprof -top -cum docs/profiles/portable-cpu.pprof
go tool pprof -top -cum docs/profiles/simd-cpu.pprof
```

If your Go distribution omits the prebuilt pprof executable, run its bundled
source with the same arguments.

```sh
go run cmd/pprof -top -cum docs/profiles/simd-cpu.pprof
```

### Hash-table experiment

On the first 250,000 rows of the local input, 8,868 names occupied 13.5% of the
65,536 starting slots. Replaying the final hash and linear probe sequence in
input order, 93.4% of accesses hit the first slot and the mean was 1.08 probes.

A separate ARM64 prototype compared 16 one-byte fingerprints at once, then
checked the matching keys. On the Apple M4, median lookup and statistics update
took 12.89 ns/row with grouped probing and 7.46 ns/row with linear probing.
This experiment used the first 131,072 real rows, precomputed hashes, warmed
tables and five 600 ms measurements per variant. It excluded parsing and I/O.
Those results guided the choice to keep linear probing.
[Go's explanation of Swiss Table group probing](https://go.dev/blog/swisstable)

## Historical correctness checks

The original processor used the following checks.

- unit and integration tests covering parallel chunk boundaries, final records
  without newlines, temperature formats, canonical rounding, UTF-16 station
  ordering, and billion-row aggregate ranges;
- the race detector and `go vet`;
- byte-for-byte output comparison on a fixed 1 GiB sample; and
- a full 15.9 GB run before accepting major changes.

The fixed sample's SHA-256 result was
`513a318caf37bd0e407ae48f1523c8d5ba7d302c88a2b135186c32ce090c5e98`.

## Evolution

The implementation progressed through these designs:

1. `bufio.Scanner`, strings, floating-point parsing, and a Go map.
2. Integer temperatures and buffered byte parsing.
3. A custom open-addressed station table.
4. Line-aligned parallel file sections and worker-local tables.
5. Correct aggregate merging with 64-bit counts and sums.
6. A fused parser/table hot path.
7. Combined word-at-a-time delimiter scanning and station hashing.
8. A fast path for the four legal temperature layouts. The SIMD refactor
   added strict digit and decimal-point checks for malformed rows in the
   middle of a buffer.

Representative warm-cache timings for the 1 GiB validation sample were:

| Stage | Time |
| --- | ---: |
| Correct parallel baseline | 0.53s |
| Worker tuning | 0.47s |
| Direct line parser | 0.33s |
| Fused parser and table update | 0.32s |
| Combined station scan and hash | 0.30s |
| Fixed-format temperature fast path | 0.25s |

On an Apple M4 with 16 GB RAM, the original scalar implementation processed the full
15.9 GB input in 4.68 seconds with 10 workers. Reading the same file into
`/dev/null` took 4.63 seconds, so the final result was effectively limited by
storage throughput on that machine.

## Original scalar design

Each worker receives a contiguous file section whose boundaries are moved to the
start of complete records. It reads through a reusable buffer and maintains only
the small incomplete record that can cross a read boundary.

Within each complete record, the hot path:

1. checks eight station-name bytes at a time for `;` or newline;
2. mixes those bytes into the station hash during the same scan;
3. parses the temperature directly when it matches a legal 1BRC layout;
4. probes a worker-local table; and
5. updates count, sum, minimum, and maximum in place.

Worker tables are merged only after parsing completes. Station keys are copied
once per worker, and full key equality is checked after hashing to preserve
correctness in the event of collisions.

## Rejected experiments

The following experiments were slower during development of the original scalar processor.

- memory mapping increased cold-start page-fault cost;
- larger read buffers did not improve throughput;
- a 32,768-slot table caused extra probing;
- cached hashes enlarged table entries enough to hurt cache behavior;
- string fingerprints and non-owning `unsafe` string views were slower than
  `bytes.Equal`;
- scanning station names with SWAR and then hashing them in a second pass was
  slower than the combined scan; and
- a fully branched direct temperature parser was slower than a compact validated
  fast path with fallback parsing.

## Reproducing the comparison

The single-worker benchmark repeatedly parses 65,536 deterministic measurements
from a 10,000-name sample drawn from the station CSV, using a warmed table.
Run each build from the repository root.

```sh
go test . -run '^$' -bench BenchmarkProcessMeasurements -benchmem -benchtime=750ms -count=6
GOEXPERIMENT=simd go test . -run '^$' -bench BenchmarkProcessMeasurements -benchmem -benchtime=750ms -count=6
```

For end-to-end timing, use the same input file and worker count and compare
the output bytes. Build once to exclude compilation.

```sh
make build build-simd
time ./bin/process -workers 10 -output /tmp/1brc-portable.txt
time ./bin/process-simd -workers 10 -output /tmp/1brc-simd.txt
cmp /tmp/1brc-portable.txt /tmp/1brc-simd.txt
```

Worker count is hardware-dependent. Override it with `-workers` and compare full
runs. Sub-three-second processing of a 15.9 GB uncached input requires sustained
storage throughput above 5.3 GB/s regardless of parser speed.
