---
slug: php-ffi-rust-cpp-go
title: Calling Rust, C++, and Go from PHP via FFI
date: 2020-06-08
summary: Benchmarking PHP 7.4 FFI against Rust, C++, and Go shared libraries, comparing libffi call overhead, cdylib exports, and cgo runtime transition costs.
---

A Foreign Function Interface (FFI) lets code in one language call compiled functions in another language. With PHP 7.4, PHP added the `FFI` extension so scripts can load shared libraries (`.so`) directly without writing a Zend C extension.

Under the hood, PHP delegates calling-convention work to `libffi`. Interpreted runtimes do not hardcode which CPU registers hold each parameter or return value for arbitrary native functions, so `libffi` builds the call frame dynamically at runtime.

This experiment measures how PHP FFI behaves across **Rust**, **C++**, and **Go** on Arch Linux (kernel `5.6.1`) with `libffi 3.2.1`. To stress both call-boundary overhead and CPU execution, every target calculates recursive `Fib(12)` inside a `1,000,000`-iteration loop (`144` per call).

```figure
ffi-bench
```

## PHP FFI setup and benchmark harness

First, enable the `ffi` extension in `php.ini` (`/etc/php/php.ini` on Arch Linux). Next, declare the C signature with `FFI::cdef()`. Note that PHP FFI has limited C preprocessor support, so `#include` and `#define` directives cannot be parsed directly in `cdef()`.

```php
$ffi = FFI::cdef(
    "int Fib(int n);",
    "/path/to/lib.so",
);
```

The benchmark script times native PHP alongside the three shared libraries using `microtime(true)`:

```php
<?php

function fib(int $n): int
{
    if ($n === 1 || $n === 2) {
        return 1;
    }
    return fib($n - 1) + fib($n - 2);
}

$start = microtime(true);
$p = 0;
for ($i = 0; $i < 1000000; $i++) {
    $p = fib(12);
}
echo '[PHP] execution time: ' . (microtime(true) - $start) . ' Result: ' . $p . PHP_EOL;

$rust_ffi = FFI::cdef("int Fib(int n);", "lib/libphp_rust_ffi.so");
$start = microtime(true);
$r = 0;
for ($i = 0; $i < 1000000; $i++) {
    $r = $rust_ffi->Fib(12);
}
echo '[RUST] execution time: ' . (microtime(true) - $start) . ' Result: ' . $r . PHP_EOL;

$cpp_ffi = FFI::cdef("int Fib(int n);", "lib/libphp_cpp_ffi.so");
$start = microtime(true);
$c = 0;
for ($i = 0; $i < 1000000; $i++) {
    $c = $cpp_ffi->Fib(12);
}
echo '[CPP] execution time: ' . (microtime(true) - $start) . ' Result: ' . $c . PHP_EOL;

$golang_ffi = FFI::cdef("int Fib(int n);", "lib/libphp_go_ffi.so");
$start = microtime(true);
$g = 0;
for ($i = 0; $i < 1000000; $i++) {
    $g = $golang_ffi->Fib(12);
}
echo '[GOLANG] execution time: ' . (microtime(true) - $start) . ' Result: ' . $g . PHP_EOL;
```

## Building the Rust shared library

Create a crate with `cargo new --lib rust_php_ffi` and export the function with the C ABI and unmangled symbol name:

```rust
// rust/src/lib.rs

#[no_mangle]
pub extern "C" fn Fib(n: i32) -> i32 {
    if n == 1 || n == 2 {
        return 1;
    }

    Fib(n - 1) + Fib(n - 2)
}
```

Without `no_mangle`, the compiler applies [name mangling](https://en.wikipedia.org/wiki/Name_mangling) to encode module and type metadata, so `libffi` cannot resolve `Fib` by name.

Configure `Cargo.toml` to emit a C-compatible dynamic library (`cdylib`) and aggressive release settings:

```toml
[package]
name = "php_ffi"
version = "0.1.0"
edition = "2018"

[lib]
crate-type = ["cdylib"]

[profile.release]
opt-level = 3
lto = "fat"
panic = "abort"
codegen-units = 1
```

Rust supports three library crate types here:

- **`cdylib`:** Produces a dynamic library with a stable C ABI for external callers such as PHP, C, or Python. This is the required choice.
- **`dylib`:** Produces a Rust-only shared library with an unstable ABI that can change between compiler releases.
- **`rlib`:** Produces a static Rust library containing metadata for linking other Rust crates.

> [!NOTE]
> **Rust 2024 edition note**
>
> The companion repository uses `edition = "2018"`. In Rust 2024 edition, `#[no_mangle]` must be written as `#[unsafe(no_mangle)]` to explicitly acknowledge the symbol-collision risk.

## Building the C++ shared library

Export the function with `extern "C"` linkage so the C++ compiler preserves the plain `Fib` symbol:

```cpp
// cpp/src/php_cpp_ffi.cpp

extern "C" int Fib(int n) {
    if (n == 1 || n == 2) {
        return 1;
    }

    return Fib(n - 1) + Fib(n - 2);
}
```

Compile it as position-independent shared code with `-O3`:

```bash
g++ -fPIC -O3 -shared src/php_cpp_ffi.cpp -o ../lib/libphp_cpp_ffi.so
```

- **`-fPIC`:** Generates position-independent code so the dynamic loader can map the library at any virtual address.
- **`-O3`:** Enables aggressive compiler optimizations.

## Building the Go shared library with cgo

Go ships a full garbage-collected runtime and goroutine scheduler. To expose Go functions as a C shared library, use [cgo](https://pkg.go.dev/cmd/cgo) with `-buildmode=c-shared`:

```go
package main

import "C"

// -buildmode=c-shared requires package main with an empty main function.
func main() {}

//export Fib
func Fib(n C.int) C.int {
	if n == 1 || n == 2 {
		return 1
	}

	return Fib(n-1) + Fib(n-2)
}
```

Notice the `//export Fib` directive has **no space** after `//`. Compile the shared object and generated header with:

```bash
go build -o ../lib/libphp_go_ffi.so -buildmode=c-shared
```

This emits both `libphp_go_ffi.so` and `libphp_go_ffi.h`. Because the benchmark already knows the single `int Fib(int n)` signature, PHP does not need to parse the generated header file.

## Build automation and benchmark results

The companion `Makefile` builds all three shared libraries and runs the PHP harness:

```makefile
build_cpp:
	echo 'Building cpp...'
	cd cpp && g++ -fPIC -O3 -shared src/php_cpp_ffi.cpp -o ../lib/libphp_cpp_ffi.so

build_go:
	echo 'Building golang...'
	cd golang && go build -o ../lib/libphp_go_ffi.so -buildmode=c-shared

build_rust:
	echo 'Building Rust...'
	cargo build --manifest-path rust/Cargo.toml --release && mv rust/target/release/libphp_ffi.so lib/libphp_rust_ffi.so

build: build_cpp build_go build_rust

run:
	php php/php_fib.php
```

Measured wall-clock times across `1,000,000` calls to `Fib(12)`:

| Implementation | Execution time | Result | Speedup vs PHP |
| --- | ---: | ---: | ---: |
| Rust (`cdylib`, `lto = "fat"`) | 0.32 s | 144 | 27.0x |
| C++ (`g++ -O3`) | 0.35 s | 144 | 24.7x |
| Go (`cgo`, `c-shared`) | 5.07 s | 144 | 1.7x |
| PHP 7.4 (native) | 8.68 s | 144 | 1.0x |

## Why Go cgo lagged behind Rust and C++

Rust and C++ finished in `0.32 s` and `0.35 s` because they expose a direct C ABI. Only `libffi` sits between the PHP loop and native machine code.

Go took `5.07 s` even though `C.int` maps directly to a plain C `int` with no deep value copying. The overhead comes from crossing the Go runtime boundary `1,000,000` times via `cgocallback`:

- **Thread and goroutine binding:** Each external C call must enter the Go scheduler and bind an OS thread (`M`) to a goroutine (`G`).
- **Stack switching:** Go uses growable goroutine stacks and must switch onto a Go stack frame for the call.
- **Bookkeeping:** Runtime entry and exit manage signal masks, GC safe points, and panic boundaries on every transition.

If a single FFI call performs heavy work, that fixed transition cost disappears into noise. When you invoke a tiny function one million times in a tight loop, cgo boundary transitions dominate total runtime.

## Practical takeaways

- **Batch work across the FFI boundary:** Avoid calling tiny functions millions of times from PHP. Pass larger slices or structs so native code does substantial work per call.
- **Pick direct C-ABI languages for hot FFI calls:** Rust (`cdylib`) and C/C++ avoid a secondary runtime scheduler between `libffi` and your code.
- **Watch preprocessor limits:** Keep exported headers flat and free of complex `#define` macros when passing definitions to `FFI::cdef()`.

> [!NOTE]
> **PHP 7.4 vs modern PHP 8.x**
>
> When this article was originally written for PHP 7.4, the [PHP FFI manual](https://www.php.net/manual/en/book.ffi.php) marked the extension as experimental. Modern PHP 8.x stabilizes FFI, adds OPcache preloading through `FFI::load()`, and ships a JIT compiler that shifts native PHP baselines.

Full companion source code is available in [rustatian/articles/php_ffi](https://github.com/rustatian/articles/tree/master/php_ffi).
