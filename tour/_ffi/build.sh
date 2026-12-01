#!/bin/sh
# Builds the three foreign libraries into ./build, then `wisp run` links them.
set -e
cd "$(dirname "$0")"
mkdir -p build

# C: one object file, handed to the linker by name.
cc -c -O1 -fno-stack-protector -fno-pic -ffreestanding c/stats.c -o build/stats.o

# C++: a static archive. Only the C names written in `extern "C"` are visible.
g++ -c -O2 -fno-pic cpp/inventory.cpp -o build/inventory.o
ar rcs build/libinventory.a build/inventory.o

# Rust: a shared library, found at run time through [native] in wisp.toml.
rustc --crate-type cdylib -C opt-level=2 -C panic=abort -o build/libtextkit.so rust/textkit.rs
