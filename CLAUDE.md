# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is `rxp`, a Go package implementing PCRE (Perl Compatible Regular Expressions) standards. The goal is to provide comprehensive PCRE2-compliant pattern matching with full Unicode support, high performance, and an idiomatic Go API.

## Development Commands

### Build
```bash
go build ./...
```

### Run Tests
```bash
go test ./...
```

### Run Tests with Coverage
```bash
go test -cover ./...
```

### Run a Single Test
```bash
go test -run TestName ./...
```

### Run Benchmarks
```bash
go test -bench=. ./...
```

### Linting
The project uses golangci-lint with a comprehensive configuration in `.golangci.yml`.

```bash
golangci-lint run
```

Key linters enabled:
- `staticcheck` - comprehensive static analysis
- `govet` - suspicious constructs detection
- `errcheck` - unchecked error detection
- `gocritic` - bugs, performance, and style issues
- `revive` - fast linter with strict rules (severity: error)
- `gosec` - security checks
- `dupl` - duplicate code detection
- `cyclop` - cyclomatic complexity (max: 30, package avg: 10.0)

### Format Code
```bash
go fmt ./...
```

## Architecture Guidelines

### Core Design Principles

1. **Pure Go Implementation**: Prefer pure Go over C bindings for maintainability and portability
2. **PCRE2 Compliance**: Follow PCRE2 version 10.x syntax and semantics (see PCRE-spec.md)
3. **Performance Focus**: Support both DFA and NFA execution engines, with optional JIT compilation
4. **Unicode First**: Full Unicode 15.0+ support with UTF-8 text processing

### Package Structure

The implementation should follow this logical organization:

- **Pattern Compilation**: Parse PCRE2 patterns into an internal representation
- **Execution Engines**:
  - DFA engine for simple patterns (fast, linear time)
  - NFA with backtracking for complex patterns (supports full PCRE2 features)
- **Unicode Support**: Handle Unicode properties, case folding, and grapheme clusters
- **Match Results**: Capture groups (numbered and named), match positions, and text extraction
- **Error Handling**: Detailed compile-time and runtime error reporting

### Key Types (per PCRE-spec.md)

- `Regexp`: Compiled regular expression with pattern and options
- `CompileOptions`: Configuration for pattern compilation (case sensitivity, multiline, Unicode, etc.)
- `Match`: Results from pattern matching with captured groups
- `Group`: Individual capture group with start/end positions and text
- `CompileError`: Detailed error reporting with pattern, offset, and message
- `ExecutionLimits`: Configurable limits to prevent ReDoS attacks

### PCRE2 Feature Priority

When implementing features, follow this priority order (from PCRE-spec.md):

**Must Have** (Required for PCRE2 compliance):
- Basic metacharacters (`.`, `\d`, `\w`, `\s`, etc.)
- Character classes including POSIX and Unicode properties
- All quantifiers (greedy, lazy, possessive)
- Anchors (`^`, `$`, `\A`, `\z`, `\b`, etc.)
- Capture groups (numbered and named)
- Backreferences
- Lookahead assertions

**Should Have** (Important for most use cases):
- Lookbehind assertions (fixed-length)
- Recursion and subroutines
- Conditional patterns
- Backtracking control verbs (`(*COMMIT)`, `(*PRUNE)`, etc.)

**Could Have** (Nice to have):
- Branch reset groups
- Script runs (Unicode security)
- Callouts (debugging)

### Security Considerations

- Implement backtracking limits to prevent ReDoS attacks
- Validate UTF-8 encoding and handle malformed input gracefully
- Set reasonable defaults for untrusted patterns
- Limit resource consumption (memory, recursion depth)

## Testing Strategy

Tests should cover:

1. **Unit Tests**: All syntax features from PCRE-spec.md
2. **Edge Cases**: Quantifiers, groups, Unicode boundaries
3. **Performance Benchmarks**: Compare DFA vs NFA, measure backtracking
4. **Fuzzing**: Pattern parser and executor robustness
5. **Unicode Compliance**: Test all supported Unicode properties
6. **PCRE2 Test Suite**: Adapt official PCRE2 tests where possible

## Reference Documentation

- **PCRE-spec.md**: Complete formal specification with all PCRE2 syntax, API design, and feature requirements
- **.golangci.yml**: Linting configuration with enabled/disabled rules and complexity limits

## Go Version

This project targets Go 1.25.1 as specified in `go.mod`.