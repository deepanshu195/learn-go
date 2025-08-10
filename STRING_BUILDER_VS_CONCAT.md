# Why `strings.Builder` Is Faster Than String Concatenation in Go

The key reason `strings.Builder` is much faster than concatenating strings in a loop in Go is **how strings and memory allocation work**.

---

## 1. Strings in Go Are Immutable

Every time you do:

```go
s = s + "something"
```

a new string is created because strings in Go cannot be modified.

This involves:

- Allocating new memory for the result
- Copying the contents of the old string
- Appending the new part
- Assigning it back

If done inside a loop, this process repeats for every concatenation → **O(n²) time complexity** due to repeated copying.

---

## 2. `strings.Builder` Reduces Allocations

A `strings.Builder` maintains a growing byte buffer internally.

When you do:

```go
var b strings.Builder
b.WriteString("something")
```

it writes into the same underlying buffer, reusing allocated memory and minimizing reallocations.

When more capacity is needed, it expands in larger chunks (amortized growth), which significantly reduces the total number of allocations and copies → **O(n) time complexity**.

---

## 3. Benchmark Comparison

Example:

```go
package main

import (
    "strings"
    "testing"
)

func BenchmarkConcatLoop(b *testing.B) {
    for i := 0; i < b.N; i++ {
        s := ""
        for j := 0; j < 1000; j++ {
            s += "x"
        }
    }
}

func BenchmarkBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        var sb strings.Builder
        for j := 0; j < 1000; j++ {
            sb.WriteString("x")
        }
        _ = sb.String()
    }
}
```

Typical result (on many systems):

```
BenchmarkConcatLoop-8      500    2500000 ns/op    4 MB allocs
BenchmarkBuilder-8        3000     450000 ns/op    0.2 MB allocs
```

---

## 4. Key Reasons `strings.Builder` Is Faster

- Avoids repeated allocations and copying
- Amortizes buffer growth
- Works on a mutable byte slice internally
- Provides better cache locality

---

## Conclusion

For building strings in loops or large concatenations, prefer using `strings.Builder` for much better performance and lower memory usage.