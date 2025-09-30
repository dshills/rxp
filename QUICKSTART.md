# Quick Start Guide

Get up and running with RXP in 5 minutes.

## Installation

```bash
go get github.com/dshills/rxp
```

## Basic Usage

### 1. Simple Matching

```go
package main

import (
    "fmt"
    "github.com/dshills/rxp"
)

func main() {
    re, _ := rxp.Compile("hello")
    fmt.Println(re.Match("hello world")) // true
}
```

### 2. Finding Matches

```go
re, _ := rxp.Compile(`\d+`)
match := re.FindMatch("I have 42 cats")

if match != nil {
    fmt.Println(match.Text())   // "42"
    fmt.Println(match.Start())  // 7
    fmt.Println(match.End())    // 9
}
```

### 3. Find All Matches

```go
re, _ := rxp.Compile(`\w+`)
matches := re.FindAllMatches("hello world test", -1)

for _, m := range matches {
    fmt.Println(m.Text()) // "hello", "world", "test"
}
```

### 4. Capture Groups

```go
re, _ := rxp.Compile(`(\w+)@(\w+)`)
match := re.FindMatch("user@example")

fmt.Println(match.Group(0).Text()) // "user@example" (whole match)
fmt.Println(match.Group(1).Text()) // "user"
fmt.Println(match.Group(2).Text()) // "example"
```

### 5. Named Groups

```go
re, _ := rxp.Compile(`(?P<user>\w+)@(?P<domain>\w+)`)
match := re.FindMatch("john@example")

fmt.Println(match.Named("user").Text())   // "john"
fmt.Println(match.Named("domain").Text()) // "example"
```

### 6. Case-Insensitive

```go
re, _ := rxp.CompileWithOptions("hello", rxp.CompileOptions{
    CaseInsensitive: true,
})

fmt.Println(re.Match("HELLO")) // true
fmt.Println(re.Match("Hello")) // true
```

### 7. Replace

```go
re, _ := rxp.Compile(`\d+`)

// Replace first match
result := re.Replace("I have 3 cats and 5 dogs", "X")
fmt.Println(result) // "I have X cats and 5 dogs"

// Replace all matches
result = re.ReplaceAll("I have 3 cats and 5 dogs", "X")
fmt.Println(result) // "I have X cats and X dogs"
```

### 8. Error Handling

```go
re, err := rxp.Compile(`invalid(pattern`)
if err != nil {
    // Pattern is invalid
    log.Fatal(err)
}
```

## Common Patterns

### Email Validation

```go
emailRe := rxp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
fmt.Println(emailRe.Match("user@example.com")) // true
```

### Phone Numbers

```go
phoneRe := rxp.MustCompile(`^\+?1?\d{9,15}$`)
fmt.Println(phoneRe.Match("+1234567890")) // true
```

### URLs

```go
urlRe := rxp.MustCompile(`^https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(/.*)?$`)
fmt.Println(urlRe.Match("https://example.com")) // true
```

### Dates

```go
dateRe := rxp.MustCompile(`^(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})$`)
match := dateRe.FindMatch("2025-09-30")
// Access: match.Named("year"), match.Named("month"), match.Named("day")
```

## Pattern Syntax

### Character Classes

- `\d` - Digits (0-9)
- `\w` - Word characters (a-z, A-Z, 0-9, _)
- `\s` - Whitespace
- `\D`, `\W`, `\S` - Negated versions
- `[abc]` - Character set
- `[^abc]` - Negated set
- `[a-z]` - Range

### Quantifiers

- `*` - Zero or more
- `+` - One or more
- `?` - Zero or one
- `{n}` - Exactly n
- `{n,}` - n or more
- `{n,m}` - Between n and m

### Anchors

- `^` - Start of line
- `$` - End of line
- `\b` - Word boundary
- `\B` - Non-word boundary

### Groups

- `(abc)` - Capturing group
- `(?:abc)` - Non-capturing group
- `(?P<name>abc)` - Named group

## Options

```go
rxp.CompileWithOptions(pattern, rxp.CompileOptions{
    CaseInsensitive: true,  // Case-insensitive matching
    Multiline:       true,  // ^ and $ match line boundaries
    DotAll:          true,  // . matches newlines
    Anchored:        false, // Pattern must match at start
    Unicode:         true,  // Enable Unicode support
})
```

## Next Steps

- [Full Documentation](https://pkg.go.dev/github.com/dshills/rxp)
- [Examples](examples/)
- [PCRE2 Reference](PCRE-spec.md)
- [Contributing Guide](CONTRIBUTING.md)

## Need Help?

- [GitHub Issues](https://github.com/dshills/rxp/issues)
- [GitHub Discussions](https://github.com/dshills/rxp/discussions)
