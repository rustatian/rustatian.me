---
slug: go-ldflags-w-and-s
title: Using -w and -s ldflags in Go
date: 2019-08-27
summary: Inspecting ELF section headers, DWARF tables, and Delve behavior to show why combining -s and -w in Go -ldflags is redundant.
tags: Go, ELF, Compiler
---

Many Go build scripts pass `-ldflags="-w -s"` together to shrink compiled binaries. Those two flags overlap: [`cmd/link`](https://pkg.go.dev/cmd/link) defines `-s` as omitting both the symbol table and debug information, which already implies `-w`.

To verify what each flag removes inside a real Linux ELF binary, compile a small program three ways and inspect its section headers with `readelf -S`, `objdump`, and Delve (`go1.12.6`, Linux `x86_64`).

```figure
elf-sections
```

## Inspecting an unstripped Go binary

Build a baseline binary without linker flags:

```bash
go build -o simple_build cmd/main.go
readelf -S simple_build
```

The unstripped ELF file contains `37` sections (`[0]` through `[36]`, ending at offset `0x18d2a6e`, roughly `24.82 MiB`):

- **Code and read-only data:** `[1] .text` (`0x7394c3` bytes) and `[3] .rodata` (`0x6177dd` bytes).
- **Go runtime metadata:** `[14] .gosymtab` (`0` bytes) and `[15] .gopclntab` (`0x575a27` bytes).
- **DWARF debug sections (`[24]`–`[32]`):** `.zdebug_abbrev`, `.zdebug_line`, `.zdebug_frame`, `.zdebug_pubnames`, `.zdebug_pubtypes`, `.debug_gdb_scripts`, `.zdebug_info`, `.zdebug_loc`, and `.zdebug_ranges` (spanning `0x131a000` to `0x16ed000`).
- **ELF symbol and string tables:** `[35] .symtab` (`0x0a5f90` bytes) and `[36] .strtab` (`0x13fade` bytes).

## Reading DWARF debug info and locating functions

[DWARF](https://en.wikipedia.org/wiki/DWARF) stores source-to-machine mappings used by debuggers alongside ELF metadata (see Go's own generator in [`cmd/link/internal/ld/dwarf.go`](https://go.dev/src/cmd/link/internal/ld/dwarf.go)). Inspect `.zdebug_info` and disassemble a function address from it:

```bash
objdump --dwarf=info simple_build > main.txt
objdump -d --start-address=0x44f930 --stop-address=0x44f940 simple_build
```

Inside `DW_TAG_compile_unit` for `main`, `DW_AT_low_pc` and `DW_AT_high_pc` record static instruction-pointer (`RIP` on `x86_64`) bounds for each compiled function. For the user entry function `main.main` (called by `runtime.main`), `0x44f930` points to `nop; retq` followed by `int3` alignment padding because the sample `main()` body is empty.

```figure
dwarf-lookup
```

## Stripping DWARF with -w

Rebuild with `-ldflags="-w"` to drop DWARF debug tables only:

```bash
go build -ldflags="-w" -o build_with_w cmd/main.go
readelf -S build_with_w
```

Sections `[24]` through `[32]` disappear completely, dropping the binary from `24.82 MiB` down to `21.00 MiB`. The removed span (`0x16ed000 - 0x131a000 = 0x3d3000`) saves **`4,009,984 bytes`** (`3.82 MiB` / `4.01 MB`). Sections `[26] .symtab` and `[27] .strtab` remain intact and shift down to offset `0x131a000`.

Trying to attach [Delve](https://github.com/go-delve/delve) now fails as expected because DWARF information is missing:

```bash
dlv --listen=:43671 --headless=true --api-version=2 --accept-multiclient exec ./build_with_w
# API server listening at: [::]:43671
# could not launch process: could not open debug info
```

## Stripping symbols and DWARF with -s

Now rebuild with `-ldflags="-s"` alone:

```bash
go build -ldflags="-s" -o build_with_s cmd/main.go
readelf -S build_with_s
```

Both the DWARF sections and the ELF [`.symtab`](https://refspecs.linuxbase.org/elf/gabi4+/ch4.symtab.html) / [`.strtab`](https://refspecs.linuxbase.org/elf/gabi4+/ch4.strtab.html) sections vanish. Removing `.symtab` (`0x0a5f90`) and `.strtab` (`0x13fade`) drops another **`1,989,230 bytes`** (`1.90 MiB`), shrinking the binary to `19.10 MiB` (`5.72 MiB` saved in total).

> [!NOTE]
> **Stack traces stay readable and `-w` is implied**
>
> In Go's `cmd/link`, `-s` automatically implies `-w` (pass `-ldflags="-s -w=0"` only if you intentionally want to strip `.symtab` while keeping DWARF). Even with `-s`, Go keeps `[15] .gopclntab` (`0x575a27` bytes), so runtime panic stack traces retain function names and line numbers.

## Flag summary

| Flags | Binary size (sample) | DWARF sections | ELF `.symtab` / `.strtab` | `.gopclntab` | Delve |
| --- | ---: | :---: | :---: | :---: | :---: |
| None (default) | 24.82 MiB | Kept | Kept | Kept | Works |
| `-ldflags="-w"` | 21.00 MiB (-3.82 MiB) | Removed | Kept | Kept | Fails |
| `-ldflags="-s"` | 19.10 MiB (-5.72 MiB) | Removed | Removed | Kept | Fails |
| `-ldflags="-w -s"` | 19.10 MiB (redundant) | Removed | Removed | Kept | Fails |
| `-ldflags="-s -w=0"` | ~22.92 MiB | Kept | Removed | Kept | Partial |

Use `-w` only when you want to drop DWARF while keeping ELF symbols. When you want a smaller release binary, use `-s` alone.
