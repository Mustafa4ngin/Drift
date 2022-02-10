# Drift

A statically-typed, expression-oriented programming language interpreter written in Go.

## Features

- **Expression-oriented**: Everything is an expression, including `if/else` and `match`
- **Static typing**: Optional type annotations with full type inference
- **First-class functions**: Closures, higher-order functions, partial application
- **Pattern matching**: Exhaustive `match` expressions with wildcard support
- **Pipe operator**: Chain transformations with `|>`
- **Mutable bindings**: Explicit `mut` keyword for mutable variables
- **Rich standard library**: Math, string, and collection operations built-in

## Quick Start

```bash
# Build
go build -o drift ./cmd/drift

# Run a file
./drift examples/fibonacci.drift

# Start REPL
./drift
```

## Language Overview

```drift
// Variables
let x: int = 42
let mut counter = 0

// Functions
fn fibonacci(n: int) -> int {
    if n <= 1 { n } else { fibonacci(n - 1) + fibonacci(n - 2) }
}

// Pattern matching
let label = match fibonacci(10) {
    0 => "zero"
    1 => "one"
    _ => "many"
}

// Arrays and pipes
let nums = [1, 2, 3, 4, 5]
let total = nums |> sum
```

## Project Structure

```
Drift/
├── cmd/drift/          # CLI entry point
├── pkg/
│   ├── token/          # Token types and definitions
│   ├── lexer/          # Tokenizer/scanner
│   ├── ast/            # Abstract syntax tree nodes
│   ├── parser/         # Recursive descent + Pratt parser
│   ├── typesys/        # Type system definitions
│   ├── checker/        # Static type checker
│   ├── object/         # Runtime value types
│   ├── evaluator/      # Tree-walking interpreter
│   ├── environ/        # Scope and environment management
│   ├── stdlib/         # Built-in functions and operations
│   ├── repl/           # Interactive REPL
│   └── errors/         # Error types with source locations
├── examples/           # Sample Drift programs
└── integration/        # Integration tests
```

## Built-in Functions

| Category | Functions |
|----------|-----------|
| **Core** | `print`, `println`, `len`, `str`, `int`, `float`, `type` |
| **Collections** | `push`, `pop`, `keys`, `values`, `contains`, `sum`, `sort`, `reverse` |
| **Higher-order** | `map`, `filter`, `reduce` |
| **Strings** | `join`, `split`, `trim`, `upper`, `lower`, `replace`, `starts_with`, `ends_with`, `chars` |
| **Math** | `abs`, `max`, `min`, `pow`, `sqrt`, `floor`, `ceil`, `round`, `clamp` |

## Testing

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run benchmarks
go test ./integration/ -bench=.
```

## License

MIT