# RXP Examples

This directory contains examples demonstrating various features of the RXP library.

## Running Examples

```bash
# Run basic examples
go run examples/basic/main.go

# Run validation examples
go run examples/validation/main.go
```

## Examples

### Basic (`basic/main.go`)

Demonstrates fundamental RXP features:
- Simple pattern matching
- Finding matches in text
- Capture groups (numbered and named)
- Case-insensitive matching
- Replace operations

### Validation (`validation/main.go`)

Common validation patterns:
- Email addresses
- Phone numbers
- URLs
- IPv4 addresses
- Password strength

## Creating Your Own Examples

To create a new example:

1. Create a new directory under `examples/`
2. Add a `main.go` file
3. Use the module path: `github.com/dshills/rxp`
4. Document the example in this README

## Example Template

```go
package main

import (
    "fmt"
    "log"

    "github.com/dshills/rxp"
)

func main() {
    // Create a pattern
    re, err := rxp.Compile(`your-pattern`)
    if err != nil {
        log.Fatal(err)
    }

    // Use the pattern
    if re.Match("your text") {
        fmt.Println("Matched!")
    }
}
```

## Additional Resources

- [API Documentation](https://pkg.go.dev/github.com/dshills/rxp)
- [PCRE2 Specification](../PCRE-spec.md)
- [Main README](../README.md)
