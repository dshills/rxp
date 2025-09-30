# PCRE Regular Expression Package Specification

## 1. Overview

This specification defines a Go package implementing PCRE (Perl Compatible Regular Expressions) standards, providing comprehensive pattern matching capabilities compatible with PCRE2 syntax and semantics.

### 1.1 Goals

- Full PCRE2 syntax compliance
- High-performance pattern matching with optional JIT compilation
- Unicode support with comprehensive property matching
- Safe, idiomatic Go API
- Compatibility with standard Go `regexp` package where applicable

### 1.2 Non-Goals

- PCRE1 (legacy) compatibility
- POSIX BRE/ERE emulation modes
- Direct C library bindings (pure Go implementation preferred)

## 2. Core Features

### 2.1 Pattern Syntax

#### 2.1.1 Character Matching

| Syntax | Description |
|--------|-------------|
| `.` | Match any character except newline (unless DOTALL mode) |
| `\d` | Decimal digit [0-9] |
| `\D` | Non-digit |
| `\w` | Word character [a-zA-Z0-9_] |
| `\W` | Non-word character |
| `\s` | Whitespace [ \t\n\r\f\v] |
| `\S` | Non-whitespace |
| `\h` | Horizontal whitespace |
| `\H` | Non-horizontal whitespace |
| `\v` | Vertical whitespace |
| `\V` | Non-vertical whitespace |
| `\N` | Non-newline character |
| `\R` | Any Unicode newline sequence |

#### 2.1.2 Character Classes

```
[abc]           Positive character class (a, b, or c)
[^abc]          Negative character class (not a, b, or c)
[a-z]           Range (a through z)
[a-zA-Z0-9]     Multiple ranges
[\d\s]          Union of escape sequences
[[:alpha:]]     POSIX character class
[[:^digit:]]    Negated POSIX class
[\p{Lu}]        Unicode property (uppercase letter)
[\P{Sc}]        Negated Unicode property (not currency symbol)
```

**POSIX Classes:**
- `[:alnum:]` - Alphanumeric
- `[:alpha:]` - Alphabetic
- `[:ascii:]` - ASCII characters
- `[:blank:]` - Space and tab
- `[:cntrl:]` - Control characters
- `[:digit:]` - Decimal digits
- `[:graph:]` - Printable characters (excluding space)
- `[:lower:]` - Lowercase letters
- `[:print:]` - Printable characters (including space)
- `[:punct:]` - Punctuation
- `[:space:]` - Whitespace
- `[:upper:]` - Uppercase letters
- `[:word:]` - Word characters
- `[:xdigit:]` - Hexadecimal digits

#### 2.1.3 Unicode Properties

Full support for Unicode properties:
```
\p{L}           Letter
\p{Lu}          Uppercase letter
\p{Ll}          Lowercase letter
\p{N}           Number
\p{P}           Punctuation
\p{Script=Greek}  Script-specific matching
\p{InBasicLatin}  Block-based matching
```

#### 2.1.4 Quantifiers

| Syntax | Description | Greedy |
|--------|-------------|--------|
| `?` | 0 or 1 occurrence | Yes |
| `*` | 0 or more occurrences | Yes |
| `+` | 1 or more occurrences | Yes |
| `{n}` | Exactly n occurrences | Yes |
| `{n,}` | n or more occurrences | Yes |
| `{n,m}` | Between n and m occurrences | Yes |
| `??` | Lazy 0 or 1 | No |
| `*?` | Lazy 0 or more | No |
| `+?` | Lazy 1 or more | No |
| `{n,m}?` | Lazy range | No |
| `?+` | Possessive 0 or 1 | Possessive |
| `*+` | Possessive 0 or more | Possessive |
| `++` | Possessive 1 or more | Possessive |
| `{n,m}+` | Possessive range | Possessive |

**Possessive quantifiers** never backtrack, even if backtracking would allow the overall pattern to match.

#### 2.1.5 Anchors

| Syntax | Description |
|--------|-------------|
| `^` | Start of string (or line in MULTILINE mode) |
| `$` | End of string (or line in MULTILINE mode) |
| `\A` | Absolute start of string |
| `\Z` | Absolute end of string (before final newline) |
| `\z` | Absolute end of string |
| `\b` | Word boundary |
| `\B` | Non-word boundary |
| `\G` | First matching position in subject |

### 2.2 Grouping and Capturing

#### 2.2.1 Capture Groups

```
(pattern)              Numbered capture group (group 1, 2, etc.)
(?<name>pattern)       Named capture group
(?'name'pattern)       Alternative named capture syntax
(?:pattern)            Non-capturing group
(?>pattern)            Atomic group (no backtracking)
```

#### 2.2.2 Backreferences

```
\1, \2, ...            Reference by number
\g1, \g{1}             Alternative numeric reference
\k<name>               Reference by name
\k'name'               Alternative named reference syntax
\g{name}               Alternative named reference
(?P=name)              Python-style named reference
```

#### 2.2.3 Subroutines and Recursion

```
(?R)                   Recurse entire pattern
(?1)                   Call subpattern by number
(?&name)               Call subpattern by name
(?P>name)              Python-style subroutine call
```

### 2.3 Assertions

#### 2.3.1 Lookahead

```
(?=pattern)            Positive lookahead
(?!pattern)            Negative lookahead
```

#### 2.3.2 Lookbehind

```
(?<=pattern)           Positive lookbehind
(?<!pattern)           Negative lookbehind
```

**Note:** Lookbehind patterns must have fixed-length alternatives (variable-length lookbehind is implementation-dependent).

### 2.4 Conditional Patterns

```
(?(condition)yes-pattern|no-pattern)
(?(condition)yes-pattern)

Condition types:
(?(1)...)              Check if group 1 captured
(?(<name>)...)         Check if named group captured
(?('name')...)         Alternative syntax
(?(DEFINE)...)         Define subroutines
```

### 2.5 Backtracking Control

```
(*ACCEPT)              Force successful match at current position
(*FAIL) or (*F)        Force immediate backtrack
(*COMMIT)              Prevent backtracking past this point
(*PRUNE)               Prune backtrack points
(*SKIP)                Skip to next starting position
(*SKIP:NAME)           Skip to next position after mark
(*THEN) or (*THEN:NAME) Local failure, move to next alternative
(*MARK:NAME)           Set named mark
```

### 2.6 Pattern Modifiers

#### 2.6.1 Inline Modifiers

```
(?i)                   Case-insensitive matching
(?m)                   Multiline mode (^ and $ match line boundaries)
(?s)                   DOTALL mode (. matches newline)
(?x)                   Extended mode (ignore whitespace and comments)
(?xx)                  Extra extended mode
(?J)                   Allow duplicate named groups
(?U)                   Ungreedy (swap default quantifier behavior)
(?-i)                  Turn off case-insensitive
(?i:pattern)           Apply modifier to specific group
```

#### 2.6.2 Global Modifiers

These apply to the entire pattern and must appear at the start:

```
(*UTF)                 Enable UTF mode
(*UCP)                 Enable Unicode properties
(*CRLF)                Set newline convention to CRLF
(*CR)                  Set newline convention to CR
(*LF)                  Set newline convention to LF
(*ANYCRLF)             Recognize CR, LF, or CRLF as newline
(*ANY)                 Recognize any Unicode newline sequence
(*BSR_ANYCRLF)         Set \R to match only CR, LF, or CRLF
(*BSR_UNICODE)         Set \R to match any Unicode newline
(*NO_AUTO_POSSESS)     Disable automatic possessification
(*NO_START_OPT)        Disable start-up optimizations
```

### 2.7 Special Constructs

#### 2.7.1 Comments

```
(?#comment)            Inline comment (ignored)
# comment              Comment in extended mode
```

#### 2.7.2 Branch Reset

```
(?|branch1|branch2)    Reset capture group numbering in branches
```

## 3. API Design

### 3.1 Core Types

```go
// Regexp represents a compiled regular expression
type Regexp struct {
    pattern string
    options CompileOptions
    // internal fields
}

// CompileOptions configures pattern compilation
type CompileOptions struct {
    CaseInsensitive bool
    Multiline       bool
    DotAll          bool
    Extended        bool
    Unicode         bool
    Ungreedy        bool
    // additional options
}

// Match represents a successful pattern match
type Match struct {
    groups []Group
    named  map[string]int
}

// Group represents a captured group
type Group struct {
    Start int
    End   int
    Text  string
}
```

### 3.2 Compilation

```go
// Compile compiles a regular expression pattern
func Compile(pattern string) (*Regexp, error)

// CompileWithOptions compiles with specific options
func CompileWithOptions(pattern string, opts CompileOptions) (*Regexp, error)

// MustCompile compiles a pattern, panicking on error
func MustCompile(pattern string) *Regexp
```

### 3.3 Matching Methods

```go
// Match tests if pattern matches anywhere in text
func (r *Regexp) Match(text string) bool

// MatchBytes tests if pattern matches byte slice
func (r *Regexp) MatchBytes(text []byte) bool

// FindMatch returns the first match or nil
func (r *Regexp) FindMatch(text string) *Match

// FindAllMatches returns all non-overlapping matches
func (r *Regexp) FindAllMatches(text string, n int) []*Match

// FindSubmatch returns match with captured groups
func (r *Regexp) FindSubmatch(text string) *Match
```

### 3.4 Replacement

```go
// Replace replaces first match with replacement string
func (r *Regexp) Replace(text, replacement string) string

// ReplaceAll replaces all matches
func (r *Regexp) ReplaceAll(text, replacement string) string

// ReplaceFunc replaces using a callback function
func (r *Regexp) ReplaceFunc(text string, fn func(*Match) string) string

// ReplaceAllFunc replaces all matches using callback
func (r *Regexp) ReplaceAllFunc(text string, fn func(*Match) string) string
```

### 3.5 Splitting

```go
// Split splits text by pattern matches
func (r *Regexp) Split(text string, n int) []string
```

### 3.6 Match Information

```go
// Groups returns all captured groups from match
func (m *Match) Groups() []Group

// Group returns a specific capture group by index
func (m *Match) Group(index int) (Group, bool)

// Named returns a named capture group
func (m *Match) Named(name string) (Group, bool)

// GroupCount returns the number of capture groups
func (m *Match) GroupCount() int

// Start returns the start position of the match
func (m *Match) Start() int

// End returns the end position of the match
func (m *Match) End() int

// Text returns the matched text
func (m *Match) Text() string
```

## 4. Error Handling

### 4.1 Compile Errors

The package must provide detailed error information for pattern compilation failures:

```go
type CompileError struct {
    Pattern string
    Offset  int
    Message string
}

func (e *CompileError) Error() string
```

### 4.2 Runtime Errors

Handle runtime conditions gracefully:

- **Stack overflow** in recursive patterns (configurable limit)
- **Backtracking limit** exceeded (configurable)
- **Memory limit** exceeded
- **Invalid UTF-8** sequences (when in UTF mode)

## 5. Performance Considerations

### 5.1 Optimization Features

- **DFA execution** for simple patterns
- **NFA with backtracking** for complex patterns
- **JIT compilation** (optional, platform-dependent)
- **Caching** of compiled patterns
- **Automatic possessification** to reduce backtracking
- **Study phase** to optimize pattern execution

### 5.2 Configurable Limits

```go
type ExecutionLimits struct {
    MaxBacktrackDepth  int
    MaxRecursionDepth  int
    MatchTimeout       time.Duration
    MaxMemoryUsage     int64
}
```

## 6. Unicode Support

### 6.1 Requirements

- Full Unicode 15.0+ support
- UTF-8 text processing
- Unicode property matching
- Case folding for all Unicode characters
- Grapheme cluster support
- Normalization awareness

### 6.2 Character Properties

Support all Unicode general categories, scripts, and boolean properties as defined in Unicode Standard Annex #44.

## 7. Compatibility

### 7.1 Go `regexp` Package

Provide compatibility layer for existing Go code:

```go
// AsGoRegexp returns a stdlib-compatible regexp wrapper
func (r *Regexp) AsGoRegexp() *regexp.Regexp
```

### 7.2 PCRE2 Compatibility

- Support PCRE2 version 10.x syntax
- Document deviations from PCRE2 C library
- Provide migration guide for C PCRE2 users

## 8. Testing Requirements

### 8.1 Test Coverage

- Unit tests for all syntax features
- Integration tests with real-world patterns
- Performance benchmarks
- Fuzzing for pattern parser and executor
- Unicode compliance tests
- PCRE2 test suite adaptation

### 8.2 Test Data

Include comprehensive test patterns covering:
- All metacharacters and escape sequences
- Edge cases in quantifiers and groups
- Unicode property matching
- Backtracking control
- Performance regression tests

## 9. Documentation

### 9.1 Package Documentation

- API reference with examples
- Pattern syntax quick reference
- Migration guides (from Go `regexp`, from PCRE2 C)
- Performance tuning guide
- Common pitfalls and best practices

### 9.2 Examples

Provide runnable examples for:
- Basic pattern matching
- Capture groups and backreferences
- Lookahead/lookbehind assertions
- Unicode property matching
- Replacement operations
- Performance optimization techniques

## 10. Versioning and Stability

### 10.1 Semantic Versioning

Follow semantic versioning for package releases:
- **Major**: Breaking API changes
- **Minor**: New features, backward compatible
- **Patch**: Bug fixes

### 10.2 Stability Guarantees

- Pattern syntax remains stable within major versions
- API backward compatibility within major versions
- Performance characteristics documented and maintained

## 11. Dependencies

### 11.1 Standard Library

Minimize external dependencies:
- Standard library only preferred
- Unicode data from `golang.org/x/text/unicode` if needed

### 11.2 Optional Dependencies

- JIT compilation support (platform-specific)
- Benchmarking and testing frameworks

## 12. Platform Support

### 12.1 Supported Platforms

- All platforms supported by Go 1.21+
- Optimized implementations for amd64, arm64
- Portable fallbacks for other architectures

### 12.2 Build Tags

```go
//go:build !no_jit

// Optional JIT support
```

## 13. Security Considerations

### 13.1 Regular Expression Denial of Service (ReDoS)

- Implement backtracking limits
- Provide pattern complexity analysis
- Document potentially dangerous patterns
- Offer safe defaults for untrusted patterns

### 13.2 Input Validation

- Validate UTF-8 encoding
- Handle malformed input gracefully
- Prevent buffer overflows
- Limit resource consumption

## 14. License and Copyright

The package should be released under a permissive open-source license (MIT, Apache 2.0, or BSD).

## 15. Appendix: PCRE2 Feature Matrix

| Feature | Priority | Notes |
|---------|----------|-------|
| Basic metacharacters | Must | Core functionality |
| Character classes | Must | Including POSIX and Unicode |
| Quantifiers | Must | Greedy, lazy, possessive |
| Anchors | Must | All types |
| Capture groups | Must | Numbered and named |
| Backreferences | Must | Numeric and named |
| Lookahead | Must | Positive and negative |
| Lookbehind | Should | Fixed-length required |
| Recursion | Should | Performance implications |
| Subroutines | Should | Advanced feature |
| Conditionals | Should | Less common |
| Backtracking control | Should | Advanced optimization |
| Branch reset | Could | Rare usage |
| Script runs | Could | Unicode security feature |
| Callouts | Could | Debugging feature |

**Priority Levels:**
- **Must**: Required for PCRE2 compliance
- **Should**: Important for most use cases
- **Could**: Nice to have, less critical

---

## Revision History

- **v1.0** (2025-01-30): Initial specification