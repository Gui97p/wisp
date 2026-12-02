# Benchmarks

The same programs written in Wisp, C, Go, Zig and Rust, to follow how fast the compiler's code is as optimizations land.

    make bench                      everything, 5 runs plus a warmup
    make bench ARGS="--quick"       3 runs, no warmup
    make bench ARGS="--only fib,sieve --variants wisp-release,c-O0"
    make bench ARGS="--compare last --label inline"
    python3 benchmark/bench.py --list

| program | what it stresses |
|---|---|
| call_loop | a call per iteration, with a dependency that stops the C optimizer from folding the loop |
| fib | recursion, many calls and returns |
| sieve | byte array in memory, strided writes |
| matmul | nested loops, float arithmetic, indexing |
| collatz | integer division and modulo by constants |
| bytes_hash | byte loads, 64 bit multiply, xorshift |
| std_chars | `strings.isDigit`, `isAlpha`, `isSpace`, `isUpper`, `isHex` over a 4 MB buffer (C `ctype`, Go and Rust ASCII helpers, Zig `std.ascii`) |
| std_fmt | `conv.itoa`, `conv.atoi` and `fmt.format` into a `strings.Builder` in a loop |
| std_mem | `mem.heap.alloc`, `fill`, `copy` and `free` of small blocks (C `malloc`, Go `make`, Rust `Vec`, Zig `smp_allocator`) |
| std_math | `math.abs`, `clamp`, float `abs` and `isNaN` in a hot loop |
| std_vec | `seq.Vec` append, `for-in` over it and `pop`, against C's hand-rolled vector, Go slices, Rust `Vec` and Zig `ArrayList` |
| std_sort | `slices.sort` and `binarySearch` over a million integers, against `qsort`/`bsearch`, `slices.Sort`, `sort_unstable` and `std.mem.sort` |
| std_float_text | `conv.writeFloat`, `parseFloat` and `writeFixed`: shortest float text and back, against `snprintf`/`strtod`, `strconv`, Rust formatting and `std.fmt` |
| std_map | `seq.Map<uint64, int>`: a million inserts, hits, misses and removals, against a hand-written open-addressing table in C, Go `map`, Rust `HashMap` (SipHash) and Zig `AutoHashMapUnmanaged` |
| std_map_text | the same with `string` keys (8 bytes each, slices of one buffer, so nothing is allocated per key), against the same table with FNV-1a in C, Go `map[string]`, Rust `HashMap<&str, _>` and Zig `StringHashMapUnmanaged` |
| lang_result | large struct results by value, named results and multi-value returns |
| lang_errors | a fallible call chain (`!`, `fail`, `error(...)`) and optionals (`?T`, `??`), against error codes, `error`, `Result`/`Option` and error unions |
| lang_interface | dynamic dispatch through interface values over 1024 objects of two types, against vtables in C, Go interfaces, `dyn Trait` and a Zig vtable |
| lang_variadic | typed and generic variadics fed by spreading an array, against slices in the other languages |

Every program has a version in each language, so each one is a comparison. The `std_*` programs follow what the standard library costs from one commit to the next, as well as how it compares with what the other languages ship.

Every program prints one line, and `expected.txt` holds what it must print: a variant that prints something else is reported as `WRONG OUTPUT`.

Variants: `wisp-debug`, `wisp-release` (both selected by the language name `wisp`), `c-O0`, `c-O2` (the `CC` variable picks the compiler), `go`, `zig-debug`, `zig-fast`, `rust-O0`, `rust-O2`. A variant whose tool is not installed is skipped. The Zig and Rust sources were written without a compiler at hand: fix them if they do not build.

For each program and variant the runner reports build time, binary size, min / median / stdev of the wall time, CPU time, peak memory (from a separate run, so it does not disturb the timing) and the ratio against `--ref` (default `c-O0`) and `--ref2` (default `c-O2`). The summary is the geometric mean of those ratios.

Each run is saved in `results/` as JSON with the git revision, the machine and the tool versions, and copied to `results/latest.json`. `--compare last` (or a file name) prints the change in median time against a saved run. Work in this order when optimizing: run with `--label before`, change the compiler, run with `--compare last --label after`.

To add a program, create `programs/<name>/` with a `main.<ext>` per language, a `wisp.toml` for the Wisp one, and an `expected.txt`. To add a variant, add a `Variant` to `VARIANTS` in `bench.py` (a future `wisp -O` mode goes there).
