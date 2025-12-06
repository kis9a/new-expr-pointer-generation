# Go 1.26 new(expr) Sample Code

## Overview

In Go 1.26, the `new` built-in function has been extended to accept expressions as arguments. This allows you to create pointers to literal values and expression results directly.

```go
// Until Go 1.25
age := 42
p := &age

// Go 1.26 onwards
p := new(42)
```

## Directory Structure

```
.
├── README.md
├── go.mod
├── cmd/
│   ├── demo/main.go          # Basic demo of new(expr) (Go 1.26)
│   └── demo_go125/main.go    # Traditional pattern demo (Go 1.25 compatible)
├── json_example.go           # JSON optional field examples
├── timeout_example.go        # time.Duration setting examples
├── json_example_test.go      # Equivalence test for 3 patterns
└── docs/                     # Documentation
```

## Setup

Since Go 1.26 is not yet officially released, use `gotip`.

```bash
# 1. Install gotip
go install golang.org/dl/gotip@latest
gotip download

# 2. Clone this repository
git clone https://github.com/kis9a/new-expr-pointer-generation.git
cd new-expr-pointer-generation

# 3. Verify dependencies (go.mod already exists)
gotip mod tidy
```

## Usage

### Running the Demo Program

```bash
gotip run ./cmd/demo
```

Example output:
```
=== Go 1.26 new(expr) Demonstration ===

[Example 1] Integer literal pointer:
  pInt := new(42)
  Type: *int, Value: *pInt = 42

[Example 2] String literal pointer:
  pStr := new("go")
  Type: *string, Value: *pStr = "go"
...
```

### Running Tests

```bash
gotip test ./...
```

Expected output:
```
ok  	github.com/kis9a/new-expr-pointer-generation	0.XXXs
```

## Sample Code Explanation

### 1. `cmd/demo/main.go`

Demonstrates basic usage of Go 1.26's `new(expr)`.

- Integer literal: `new(42)`
- String literal: `new("go")`
- Slice literal: `new([]int{1, 2, 3})`
- Struct literal: `new(struct{...}{...})`

### 2. `json_example.go`

Compares three patterns for handling JSON optional values (`*int`).

#### Pattern A: Temporary variable + & operator (Until Go 1.25)

```go
age := yearsSince(born)
p := Person{
    Name: name,
    Age:  &age,
}
```

#### Pattern B: Ptr helper function (Go 1.25)

```go
func Ptr[T any](v T) *T { return &v }

p := Person{
    Name: name,
    Age:  Ptr(yearsSince(born)),
}
```

#### Pattern C: new(expr) (Go 1.26 onwards)

```go
p := Person{
    Name: name,
    Age:  new(yearsSince(born)),
}
```

### 3. `timeout_example.go`

Compares patterns for creating pointers to `time.Duration` and configuration values.

#### Until Go 1.25

```go
timeout := 30 * time.Second
client.SetTimeout(&timeout)
```

#### Go 1.26 onwards

```go
client.SetTimeout(new(30 * time.Second))
```

### 4. `json_example_test.go`

Test that verifies all three patterns (`personJSONWithAmp`, `personJSONWithPtr`, `personJSONWithNewExpr`) generate the same JSON output.

## Constraints

- `new(nil)` results in a compile error (nil has no type)
- Go 1.26 is still in draft stage; specifications may change before official release
- Tested with `gotip` as of 2025-12-05

## References

- [Go 1.26 Release Notes (Draft)](https://tip.golang.org/doc/go1.26)
- [Go proposal: new(expr)](https://antonz.org/accepted/new-expr/)
- [spec: expression to create pointer to simple types #45624](https://go.dev/issue/45624)

## License

This sample code is in the public domain. Feel free to use and modify as needed.
