---
slug: bitwise-and-of-numbers-range
title: Bitwise AND of a numbers range
date: 2020-04-25
summary: Reducing bitwise AND over an integer range [m, n] from O(n - m) linear scans to O(log n) common binary prefix shifts in Rust.
tags: Rust, Algorithms
---

Given a range `[m, n]` where `0 <= m <= n <= 2147483647`, return the bitwise AND of all integers in that range, inclusive.

```text
Example 1:
Input:  [5, 7]
Output: 4

Example 2:
Input:  [0, 1]
Output: 0
```

## Linear scan baseline

The direct solution walks every integer from `m` through `n` and accumulates the bitwise AND:

```rust
pub fn range_bitwise_and(m: i32, n: i32) -> i32 {
    let mut res = m;
    for i in m..=n {
        res &= i;
    }
    res
}
```

For small ranges, this finishes immediately. For `[1, 2147483647]`, however, the loop executes over two billion iterations (`O(n - m)`) and takes roughly `730 ms` instead of nanoseconds.

## Common binary prefix observation

A [bitwise AND](https://en.wikipedia.org/wiki/Bitwise_operation) sets an output bit to `1` only when that bit is `1` in every input operand:

```text
    0101 (5)
AND 0011 (3)
  = 0001 (1)
```

Now write the range `[9, 12]` in 8-bit binary:

| Decimal | Bit 7 | Bit 6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 |
| --- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| `9` | `0` | `0` | `0` | `0` | `1` | `0` | `0` | `1` |
| `10` | `0` | `0` | `0` | `0` | `1` | `0` | `1` | `0` |
| `11` | `0` | `0` | `0` | `0` | `1` | `0` | `1` | `1` |
| `12` | `0` | `0` | `0` | `0` | `1` | `1` | `0` | `0` |
| **AND** | `0` | `0` | `0` | `0` | **`1`** | `0` | `0` | `0` |

Notice the pattern across the range:

- **Bit index 3 (value `8`)** stays `1` in every number from `9` through `12`.
- **Every bit to the right (indices `2`, `1`, `0`)** flips between `0` and `1` at least once inside the range, so its AND collapses to `0`.
- **Only `m` and `n` need comparison:** Because `[m, n]` covers consecutive integers bounded by [`2147483647`](https://en.wikipedia.org/wiki/2,147,483,647) (31 value bits), any bit position where `m` and `n` differ guarantees that every lower bit also cycles through `0` and `1`.

Shift both `m` and `n` right together until `mr == nr`. That eliminates all unstable lower bits and leaves only the shared binary prefix. Then shift the prefix left by the exact shift count to restore its position and fill lower bits with `0`.

```figure
bitwise-shift
```

## Right-shift and left-shift solution in Rust

```rust
pub fn range_bitwise_and(m: i32, n: i32) -> i32 {
    let mut shift = 0;
    let mut mr = m;
    let mut nr = n;

    while mr < nr {
        mr >>= 1;
        nr >>= 1;
        shift += 1;
    }

    nr << shift
}
```

Edge cases behave cleanly without extra branches:

- **`m == n`:** The `while mr < nr` loop executes zero times, returning `n << 0 == n`.
- **`[0, 1]`:** One right shift turns both into `0`, and `0 << 1` returns `0`.
- **Non-negative `i32`:** Because `0 <= m <= n`, sign-bit arithmetic right shift behaves identically to logical right shift and terminates in at most `31` iterations.

| Metric | Linear scan | Prefix shift |
| --- | ---: | ---: |
| Time complexity | `O(n - m)` | `O(log n)` (<= 31 shifts) |
| Space complexity | `O(1)` | `O(1)` |
| `[1, 2147483647]` steps | 2,147,483,647 | 31 |
