# Contributing to RXP

Thank you for your interest in contributing to RXP! This document provides guidelines and information for contributors.

## Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for all contributors.

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues to avoid duplicates.

**Good bug reports include:**
- Clear, descriptive title
- Steps to reproduce the issue
- Expected vs actual behavior
- Code sample demonstrating the issue
- Go version and OS
- RXP version

**Example:**

```markdown
## Bug: Case-insensitive matching fails for Unicode

**Steps to reproduce:**
1. Compile pattern with CaseInsensitive option
2. Try to match "Café" against "café"

**Expected:** Match succeeds
**Actual:** Match fails

**Code:**
\```go
re := rxp.CompileWithOptions("Café", rxp.CompileOptions{CaseInsensitive: true})
fmt.Println(re.Match("café")) // false, should be true
\```

**Environment:**
- Go 1.21.0
- RXP v0.1.0-beta
- macOS 13.0
```

### Suggesting Features

Feature requests are welcome! Please:
- Check if the feature is already requested
- Explain the use case and motivation
- Provide examples if possible
- Consider PCRE2 compatibility

### Pull Requests

1. **Fork the repository** and create your branch from `main`
2. **Make your changes** following the coding guidelines below
3. **Add tests** for any new functionality
4. **Update documentation** if needed
5. **Run the test suite** and ensure all tests pass
6. **Run the linter** and fix any issues
7. **Commit with clear messages** describing your changes
8. **Submit a pull request** with a detailed description

## Development Setup

### Prerequisites

- Go 1.21 or later
- golangci-lint (for linting)

### Clone and Build

```bash
# Clone your fork
git clone https://github.com/dshills/rxp.git
cd rxp

# Install dependencies
go mod download

# Build
go build ./...

# Run tests
go test ./...

# Run linter
golangci-lint run
```

### Project Structure

```
rxp/
├── rxp.go              # Main public API
├── match.go            # Match result types
├── options.go          # Compile options
├── errors.go           # Error types
├── internal/
│   ├── ast/            # Abstract syntax tree
│   ├── lexer/          # Tokenization
│   ├── parser/         # Pattern parsing
│   ├── compiler/       # AST to bytecode compilation
│   ├── bytecode/       # Bytecode instructions
│   ├── engine/         # Execution engines
│   │   ├── nfa/        # NFA engine
│   │   └── dfa/        # DFA engine (in development)
│   ├── unicode/        # Unicode support
│   └── selector/       # Engine selection
└── tests/              # Integration tests
```

## Coding Guidelines

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Naming Conventions

- **Exported types/functions**: Start with uppercase, clear descriptive names
- **Unexported types/functions**: Start with lowercase
- **Interfaces**: Often end in `-er` (e.g., `Compiler`, `Matcher`)
- **Test functions**: `TestXxx` for tests, `BenchmarkXxx` for benchmarks

### Code Organization

- Keep functions focused and small
- Extract complex logic into helper functions
- Use comments for non-obvious code
- Document all exported symbols with godoc comments

### Testing

**Every PR must include tests:**

```go
func TestFeatureName(t *testing.T) {
    tests := []struct {
        name    string
        pattern string
        text    string
        want    bool
    }{
        {"simple match", "hello", "hello world", true},
        {"no match", "goodbye", "hello world", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            re, err := rxp.Compile(tt.pattern)
            if err != nil {
                t.Fatalf("Compile() error = %v", err)
            }

            got := re.Match(tt.text)
            if got != tt.want {
                t.Errorf("Match() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Documentation

- Document all exported types, functions, and constants
- Use complete sentences in comments
- Include code examples for complex features
- Update README.md for significant changes

**Example:**

```go
// Compile parses a PCRE2 regular expression pattern and returns a compiled Regexp.
//
// The returned Regexp can be used for matching against multiple texts concurrently.
// It is safe for concurrent use by multiple goroutines.
//
// Example:
//
//	re, err := rxp.Compile(`\d+`)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(re.Match("hello 123")) // true
func Compile(pattern string) (*Regexp, error) {
    // ...
}
```

## Commit Messages

Use clear, descriptive commit messages following these guidelines:

### Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types

- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation only
- **style**: Formatting, missing semicolons, etc
- **refactor**: Code restructuring without behavior change
- **perf**: Performance improvement
- **test**: Adding or updating tests
- **chore**: Maintenance tasks

### Examples

```
feat(compiler): add support for possessive quantifiers

Implement possessive quantifier compilation (*+, ++, ?+, {n,m}+)
using the OpPossessiveStart/OpPossessiveEnd bytecode instructions.

Closes #42
```

```
fix(nfa): correct startPos handling in ExecuteAt

The NFA engine was ignoring the startPos parameter and always
starting at position 0, causing FindMatch to fail.

Fixes #38
```

## Review Process

1. All PRs require at least one review
2. CI must pass (tests, linting)
3. Maintainers will review within 3-5 business days
4. Address feedback and update PR
5. Once approved, maintainers will merge

## Priority Areas

We especially welcome contributions in these areas:

### High Priority
- Fix DFA engine transition construction
- Complete Unicode property matching
- Fix parser infinite loops on complex patterns
- Performance optimizations
- Additional test cases

### Medium Priority
- Documentation improvements
- Code examples
- Benchmarking suite
- Error message improvements

### Low Priority
- Additional optimization passes
- Alternative execution strategies
- Performance profiling tools

## Questions?

- Open a [Discussion](https://github.com/dshills/rxp/discussions)
- Check existing [Issues](https://github.com/dshills/rxp/issues)
- Review the [Documentation](https://pkg.go.dev/github.com/dshills/rxp)

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
