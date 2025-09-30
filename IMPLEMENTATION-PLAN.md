# RXP Implementation Plan

## Overview

This document provides a detailed, phase-by-phase implementation plan for the `rxp` PCRE2-compliant regular expression package. The plan is designed to enable autonomous implementation with maximum parallelization through specialized sub-agents.

**Estimated Timeline**: 8-12 weeks (with parallel execution)

**Architecture**: Pure Go implementation with modular design

---

## Phase 0: Architecture & Design (Week 1)

**Status**: 🔴 Not Started  
**Critical Path**: YES - Blocks all other phases  
**Agents**: `architect-reviewer`, `api-designer`

### Objectives

1. Define package structure and module boundaries
2. Design core type system and interfaces
3. Define AST node types for all PCRE2 constructs
4. Design intermediate representation (bytecode/IR) for execution
5. Plan Unicode data storage and generation strategy
6. Document architectural decisions

### Deliverables

```
rxp/
├── rxp.go                          # Public API and Regexp type
├── options.go                      # CompileOptions and ExecutionLimits
├── match.go                        # Match and Group types
├── errors.go                       # Error types
├── internal/
│   ├── ast/
│   │   ├── ast.go                  # AST node definitions
│   │   └── visitor.go              # AST visitor interface
│   ├── bytecode/
│   │   ├── instruction.go          # Bytecode instruction set
│   │   └── program.go              # Compiled program representation
│   ├── parser/
│   │   └── parser.go               # Parser interface definition
│   ├── compiler/
│   │   └── compiler.go             # Compiler interface definition
│   ├── engine/
│   │   └── engine.go               # Execution engine interface
│   └── unicode/
│       └── unicode.go              # Unicode data interface
└── doc.go                          # Package documentation
```

### Key Design Decisions

1. **AST Structure**: Define node types for:
   - Literals (characters, strings)
   - Character classes (positive, negative, ranges)
   - Quantifiers (greedy, lazy, possessive)
   - Groups (capturing, non-capturing, atomic, named)
   - Assertions (anchors, lookahead, lookbehind)
   - Backreferences (numbered, named)
   - Alternation
   - Concatenation
   - Special constructs (conditionals, recursion, backtracking control)

2. **Bytecode Instruction Set**: Design opcodes for:
   - Character matching (literal, any, class)
   - Control flow (jump, split, match)
   - Capture operations (save, restore)
   - Assertions (anchor checks, lookaround)
   - Backtracking control
   - Special operations (backreferences, recursion)

3. **Unicode Strategy**:
   - Embed compressed Unicode property tables
   - Generate code from Unicode data files
   - Fast property lookup with trie or bitmap structures

### Acceptance Criteria

- [ ] All interface definitions documented with godoc
- [ ] AST supports all PCRE2 syntax from spec
- [ ] Bytecode instruction set is complete and documented
- [ ] Architecture review completed by `architect-reviewer`
- [ ] No circular dependencies between packages

### Integration Points

- AST consumed by: Compiler
- Bytecode consumed by: NFA/DFA engines
- Unicode data consumed by: Parser, Compiler, Engines

---

## Phase 1: Foundation (Week 1-2)

**Status**: 🔴 Not Started  
**Dependencies**: Phase 0  
**Agents**: `golang-pro`, `code-reviewer`

### Objectives

1. Implement lexer/tokenizer for pattern scanning
2. Implement error types with detailed messages
3. Set up testing infrastructure
4. Implement basic utilities (character type checking, escape handling)

### Deliverables

```
internal/
├── lexer/
│   ├── lexer.go                    # Lexer implementation
│   ├── lexer_test.go               # Lexer unit tests
│   ├── token.go                    # Token types and definitions
│   └── token_test.go               # Token tests
├── errs/
│   ├── compile_error.go            # CompileError implementation
│   ├── runtime_error.go            # Runtime error types
│   └── errors_test.go              # Error tests
└── util/
    ├── utf8.go                     # UTF-8 utilities
    ├── escape.go                   # Escape sequence handling
    └── util_test.go                # Utility tests
```

### Key Components

1. **Lexer**: 
   - Tokenize pattern into: literals, metacharacters, operators, groups, modifiers
   - Handle escape sequences correctly
   - Track position for error reporting
   - Support all PCRE2 special characters

2. **Error Types**:
   - `CompileError`: pattern, offset, message, cause
   - `RuntimeError`: type (stack overflow, timeout, etc.)
   - Detailed error messages matching PCRE2 format

3. **Testing Infrastructure**:
   - Table-driven test helpers
   - Pattern/input/expected result test format
   - Benchmark harness

### Acceptance Criteria

- [ ] Lexer correctly tokenizes all PCRE2 syntax
- [ ] Error messages include pattern, position, and clear description
- [ ] 100% test coverage for lexer and utilities
- [ ] Code review passed by `code-reviewer`

### Integration Points

- Lexer consumed by: Parser
- Errors used by: All components

---

## Phase 2: Parser Components (Week 2-4) - PARALLEL

**Status**: 🔴 Not Started  
**Dependencies**: Phase 1  
**Parallelization**: 5 sub-tasks can run concurrently

### Phase 2a: Character Classes and Metacharacters

**Agent**: `golang-pro`

#### Objectives
- Parse literal characters and escape sequences
- Parse character classes `[...]` with ranges
- Parse POSIX classes `[:alpha:]`
- Parse Unicode properties `\p{...}`
- Parse shorthand classes `\d`, `\w`, `\s`, etc.

#### Deliverables
```
internal/parser/
├── char_class.go                   # Character class parsing
├── char_class_test.go              # Tests
├── metachar.go                     # Metacharacter parsing
└── metachar_test.go                # Tests
```

#### Acceptance Criteria
- [ ] Parses all character escapes from spec section 2.1.1
- [ ] Parses all POSIX classes from spec section 2.1.2
- [ ] Parses Unicode properties (defer property validation to Phase 4)
- [ ] Handles negated classes `[^...]`
- [ ] Handles nested classes and unions

---

### Phase 2b: Quantifiers

**Agent**: `golang-pro`

#### Objectives
- Parse greedy quantifiers `*`, `+`, `?`, `{n,m}`
- Parse lazy quantifiers `*?`, `+?`, `??`, `{n,m}?`
- Parse possessive quantifiers `*+`, `++`, `?+`, `{n,m}+`
- Validate quantifier ranges

#### Deliverables
```
internal/parser/
├── quantifier.go                   # Quantifier parsing
└── quantifier_test.go              # Tests
```

#### Acceptance Criteria
- [ ] All quantifier types from spec section 2.1.4
- [ ] Validates min <= max in range quantifiers
- [ ] Detects and reports invalid quantifiers
- [ ] Associates quantifiers with preceding expression

---

### Phase 2c: Groups

**Agent**: `golang-pro`

#### Objectives
- Parse numbered capture groups `(...)`
- Parse named capture groups `(?<name>...)`, `(?'name'...)`
- Parse non-capturing groups `(?:...)`
- Parse atomic groups `(?>...)`
- Track group numbering

#### Deliverables
```
internal/parser/
├── group.go                        # Group parsing
├── group_test.go                   # Tests
└── group_tracker.go                # Group numbering tracker
```

#### Acceptance Criteria
- [ ] All group types from spec section 2.2
- [ ] Correctly numbers groups
- [ ] Validates group names (no duplicates unless (?J) mode)
- [ ] Handles nested groups

---

### Phase 2d: Anchors and Assertions

**Agent**: `golang-pro`

#### Objectives
- Parse anchors: `^`, `$`, `\A`, `\Z`, `\z`, `\b`, `\B`, `\G`
- Parse lookahead assertions: `(?=...)`, `(?!...)`
- Parse lookbehind assertions: `(?<=...)`, `(?<!...)`

#### Deliverables
```
internal/parser/
├── anchor.go                       # Anchor parsing
├── anchor_test.go                  # Tests
├── assertion.go                    # Assertion parsing
└── assertion_test.go               # Tests
```

#### Acceptance Criteria
- [ ] All anchors from spec section 2.1.5
- [ ] All assertions from spec section 2.3
- [ ] Validates lookbehind patterns (track for fixed-length requirement)

---

### Phase 2e: Backreferences

**Agent**: `golang-pro`

#### Objectives
- Parse numeric backreferences: `\1`, `\g1`, `\g{1}`
- Parse named backreferences: `\k<name>`, `\k'name'`, `\g{name}`, `(?P=name)`
- Validate backreference targets exist

#### Deliverables
```
internal/parser/
├── backref.go                      # Backreference parsing
└── backref_test.go                 # Tests
```

#### Acceptance Criteria
- [ ] All backreference syntaxes from spec section 2.2.2
- [ ] Validates referenced groups exist
- [ ] Handles forward references (allowed in PCRE2)

---

### Phase 2 Integration

**Agent**: `golang-pro`

#### Objective
Integrate all parser components into main parser

#### Deliverables
```
internal/parser/
├── parser.go                       # Main parser implementation
└── parser_test.go                  # Integration tests
```

#### Acceptance Criteria
- [ ] Parser produces complete AST for basic patterns
- [ ] All Phase 2a-2e components integrated
- [ ] Integration tests pass

---

## Phase 3: Advanced Parser Features (Week 4-5)

**Status**: 🔴 Not Started  
**Dependencies**: Phase 2  
**Agent**: `golang-pro`

### Objectives

1. Parse conditional patterns `(?(condition)yes|no)`
2. Parse recursion `(?R)` and subroutines `(?1)`, `(?&name)`
3. Parse backtracking control verbs `(*COMMIT)`, `(*PRUNE)`, etc.
4. Parse pattern modifiers `(?i)`, `(?m)`, `(?s)`, `(?x)`, etc.
5. Parse global modifiers `(*UTF)`, `(*UCP)`, etc.
6. Parse comments `(?#...)` and extended mode whitespace
7. Parse branch reset groups `(?|...)`

### Deliverables

```
internal/parser/
├── conditional.go                  # Conditional pattern parsing
├── conditional_test.go
├── recursion.go                    # Recursion/subroutine parsing
├── recursion_test.go
├── backtrack_control.go            # Backtracking verbs
├── backtrack_control_test.go
├── modifier.go                     # Pattern modifiers
├── modifier_test.go
└── comment.go                      # Comment handling
```

### Acceptance Criteria

- [ ] All conditional forms from spec section 2.4
- [ ] All recursion/subroutine forms from spec section 2.2.3
- [ ] All backtracking verbs from spec section 2.5
- [ ] All inline and global modifiers from spec section 2.6
- [ ] Extended mode correctly ignores whitespace and comments
- [ ] Branch reset correctly renumbers groups
- [ ] Parser produces complete AST for all PCRE2 syntax

---

## Phase 4: Unicode Support (Week 2-5) - PARALLEL

**Status**: 🔴 Not Started  
**Dependencies**: Phase 0 (can run parallel to Phase 2-3)  
**Agent**: `golang-pro`

### Objectives

1. Generate Unicode property tables from Unicode data files
2. Implement property lookup (categories, scripts, blocks)
3. Implement case folding (simple and full)
4. Implement grapheme cluster support
5. Implement `\R` newline matching

### Deliverables

```
internal/unicode/
├── generate/
│   ├── gen.go                      # Code generator for Unicode tables
│   └── ucd/                        # Unicode Character Database files
├── property.go                     # Property lookup implementation
├── property_test.go
├── case.go                         # Case folding
├── case_test.go
├── grapheme.go                     # Grapheme cluster support
├── grapheme_test.go
├── tables.go                       # Generated property tables (auto-gen)
└── unicode_test.go                 # Integration tests
```

### Key Components

1. **Code Generator**:
   - Parse UCD data files (UnicodeData.txt, Scripts.txt, Blocks.txt, etc.)
   - Generate Go code with compressed property tables
   - Use bitmap or range-based encoding for efficiency

2. **Property Lookup**:
   - Fast lookup for general categories (Lu, Ll, Nd, etc.)
   - Script matching (Greek, Cyrillic, etc.)
   - Block matching (BasicLatin, etc.)
   - Binary properties (Alphabetic, White_Space, etc.)

3. **Case Folding**:
   - Simple case folding for ASCII
   - Full Unicode case folding
   - Case-insensitive matching support

### Acceptance Criteria

- [ ] Supports Unicode 15.0+ properties
- [ ] All general categories from spec section 2.1.3
- [ ] All major scripts and blocks
- [ ] Case folding matches PCRE2 behavior
- [ ] Property lookup performance < 100ns per lookup
- [ ] Generated tables are compact (< 500KB)

---

## Phase 5: Compilation (Week 5-6)

**Status**: 🔴 Not Started  
**Dependencies**: Phase 2, Phase 3  
**Agent**: `golang-pro`

### Objectives

1. Compile AST to bytecode/IR
2. Implement optimization passes
3. Handle group numbering and name resolution
4. Calculate fixed-length requirements for lookbehind
5. Implement automatic possessification

### Deliverables

```
internal/compiler/
├── compiler.go                     # Main compiler
├── compiler_test.go
├── optimize.go                     # Optimization passes
├── optimize_test.go
├── fixedlength.go                  # Fixed-length analysis
└── possessify.go                   # Automatic possessification
```

### Key Components

1. **AST to Bytecode**:
   - Walk AST and emit bytecode instructions
   - Resolve group references
   - Allocate capture slots
   - Validate pattern constraints

2. **Optimizations**:
   - Constant folding
   - Dead code elimination
   - Automatic possessification for performance
   - Common substring elimination

3. **Analysis**:
   - Calculate fixed-length for lookbehind validation
   - Detect infinite loops
   - Estimate complexity for ReDoS prevention

### Acceptance Criteria

- [ ] Compiles all parsed patterns to bytecode
- [ ] Validates lookbehind patterns are fixed-length
- [ ] Detects invalid recursion patterns
- [ ] Optimization improves performance (benchmark)
- [ ] Bytecode is compact and efficient

---

## Phase 6: Execution Engines (Week 6-8) - PARALLEL

**Status**: 🔴 Not Started  
**Dependencies**: Phase 5  
**Parallelization**: 2 engines can be developed concurrently

### Phase 6a: NFA Engine

**Agent**: `golang-pro`

#### Objectives
- Implement backtracking NFA execution
- Support all PCRE2 features (recursion, backreferences, etc.)
- Implement execution limits (backtrack depth, time)
- Handle capture group saving/restoring
- Implement backtracking control verbs

#### Deliverables
```
internal/engine/nfa/
├── nfa.go                          # NFA engine implementation
├── nfa_test.go
├── state.go                        # NFA state representation
├── thread.go                       # Thread (execution context)
├── backtrack.go                    # Backtracking implementation
└── limits.go                       # Execution limits enforcement
```

#### Key Components
1. **Core NFA**:
   - Thread pool for execution contexts
   - Stack for backtracking
   - Capture group state management

2. **Backtracking**:
   - Save/restore points
   - Efficient stack management
   - Loop detection

3. **Special Features**:
   - Backreference matching
   - Recursion implementation
   - Conditional evaluation
   - Backtracking control verbs

#### Acceptance Criteria
- [ ] Correctly executes all PCRE2 patterns
- [ ] Respects execution limits
- [ ] Handles recursion depth limits
- [ ] Backtracking control verbs work correctly
- [ ] Performance benchmarks meet targets

---

### Phase 6b: DFA Engine

**Agent**: `golang-pro`

#### Objectives
- Implement DFA execution for simple patterns
- Detect patterns suitable for DFA execution
- Optimize for linear-time performance
- Fall back to NFA for unsupported features

#### Deliverables
```
internal/engine/dfa/
├── dfa.go                          # DFA engine implementation
├── dfa_test.go
├── state.go                        # DFA state management
└── builder.go                      # DFA construction from bytecode
```

#### Key Components
1. **DFA Construction**:
   - Convert bytecode to DFA states
   - Detect unsupported features
   - State minimization

2. **DFA Execution**:
   - Linear-time matching
   - No backtracking
   - Multiple simultaneous state tracking

#### Acceptance Criteria
- [ ] Correctly identifies DFA-compatible patterns
- [ ] Linear-time performance for simple patterns
- [ ] Falls back to NFA for complex features
- [ ] Performance 2-5x faster than NFA for simple patterns

---

### Phase 6 Integration

**Agent**: `golang-pro`

#### Objective
Create unified engine interface that selects NFA or DFA

#### Deliverables
```
internal/engine/
├── engine.go                       # Unified engine interface
├── selector.go                     # Engine selection logic
└── engine_test.go                  # Integration tests
```

#### Acceptance Criteria
- [ ] Automatically selects appropriate engine
- [ ] Seamless fallback from DFA to NFA
- [ ] Performance characteristics documented

---

## Phase 7: Public API (Week 8-9)

**Status**: 🔴 Not Started  
**Dependencies**: Phase 6  
**Agents**: `golang-pro`, `api-designer`

### Objectives

1. Implement public `Regexp` type and methods
2. Implement compilation functions
3. Implement matching methods
4. Implement replacement methods
5. Implement splitting methods
6. Implement `Match` and `Group` types
7. Write comprehensive API documentation

### Deliverables

```
rxp.go                              # Main API (Compile, MustCompile, etc.)
match.go                            # Match type methods
replace.go                          # Replacement operations
split.go                            # Split operations
options.go                          # CompileOptions
examples_test.go                    # API examples
doc.go                              # Package documentation
```

### Key Components

1. **Compilation**:
   ```go
   func Compile(pattern string) (*Regexp, error)
   func CompileWithOptions(pattern string, opts CompileOptions) (*Regexp, error)
   func MustCompile(pattern string) *Regexp
   ```

2. **Matching**:
   ```go
   func (r *Regexp) Match(text string) bool
   func (r *Regexp) MatchBytes(text []byte) bool
   func (r *Regexp) FindMatch(text string) *Match
   func (r *Regexp) FindAllMatches(text string, n int) []*Match
   ```

3. **Replacement**:
   ```go
   func (r *Regexp) Replace(text, replacement string) string
   func (r *Regexp) ReplaceAll(text, replacement string) string
   func (r *Regexp) ReplaceFunc(text string, fn func(*Match) string) string
   ```

4. **Match Information**:
   ```go
   func (m *Match) Groups() []Group
   func (m *Match) Group(index int) (Group, bool)
   func (m *Match) Named(name string) (Group, bool)
   func (m *Match) Text() string
   ```

### Acceptance Criteria

- [ ] All API methods from spec section 3 implemented
- [ ] Comprehensive godoc documentation
- [ ] Runnable examples for all major features
- [ ] API review approved by `api-designer`
- [ ] Follows Go idioms and conventions

---

## Phase 8: Testing & Optimization (Week 9-12)

**Status**: 🔴 Not Started  
**Dependencies**: Phase 7  
**Agents**: `code-reviewer`, `debugger`, `golang-pro`

### Objectives

1. Comprehensive unit test coverage
2. Integration tests with real-world patterns
3. Performance benchmarks
4. Fuzzing for robustness
5. PCRE2 test suite adaptation
6. Performance optimization
7. Documentation review

### Deliverables

```
testdata/
├── patterns.txt                    # Test patterns
├── pcre2_tests/                    # Adapted PCRE2 test suite
└── corpus/                         # Fuzzing corpus

*_test.go                           # Tests for each package
benchmark_test.go                   # Performance benchmarks
fuzz_test.go                        # Fuzz tests
```

### Testing Strategy

1. **Unit Tests**:
   - Every parser component
   - Every compiler optimization
   - Every engine feature
   - Edge cases for quantifiers, groups, etc.
   - Target: 90%+ coverage

2. **Integration Tests**:
   - End-to-end pattern matching
   - Real-world regex patterns
   - Cross-feature interactions
   - Error conditions

3. **Performance Tests**:
   - Simple patterns (DFA)
   - Complex patterns (NFA)
   - Pathological cases (ReDoS)
   - Memory usage profiling

4. **Fuzzing**:
   - Pattern parser fuzzing
   - Engine execution fuzzing
   - UTF-8 boundary fuzzing

5. **PCRE2 Compatibility**:
   - Adapt official PCRE2 test suite
   - Document deviations
   - Track compatibility score

### Optimization Targets

- **Parser**: < 1μs per pattern character
- **Compiler**: < 10μs for typical pattern
- **DFA Engine**: > 100 MB/s throughput
- **NFA Engine**: > 10 MB/s throughput
- **Memory**: < 1KB per compiled pattern
- **UTF-8 Handling**: Near-native string performance

### Acceptance Criteria

- [ ] 90%+ code coverage
- [ ] All PCRE2 "must have" features pass tests
- [ ] Zero known crashes or panics
- [ ] Performance targets met
- [ ] Fuzzing runs 1M+ iterations without crashes
- [ ] Documentation complete and reviewed
- [ ] golangci-lint passes with zero errors

---

## Agent Assignment Summary

### Phase 0 (Week 1)
- **architect-reviewer**: Architecture design, review all interfaces
- **api-designer**: API design, user-facing types

### Phase 1 (Week 1-2)
- **golang-pro**: Implementation
- **code-reviewer**: Code review

### Phase 2 (Week 2-4) - PARALLEL
- **golang-pro #1**: Phase 2a (Character classes)
- **golang-pro #2**: Phase 2b (Quantifiers)
- **golang-pro #3**: Phase 2c (Groups)
- **golang-pro #4**: Phase 2d (Anchors/Assertions)
- **golang-pro #5**: Phase 2e (Backreferences)
- **golang-pro #6**: Phase 2 Integration
- **code-reviewer**: Continuous review

### Phase 3 (Week 4-5)
- **golang-pro**: Implementation
- **code-reviewer**: Code review

### Phase 4 (Week 2-5) - PARALLEL with Phase 2-3
- **golang-pro**: Unicode implementation
- **code-reviewer**: Code review

### Phase 5 (Week 5-6)
- **golang-pro**: Compiler implementation
- **code-reviewer**: Code review

### Phase 6 (Week 6-8) - PARALLEL
- **golang-pro #1**: NFA engine
- **golang-pro #2**: DFA engine
- **golang-pro #3**: Engine integration
- **code-reviewer**: Review both engines

### Phase 7 (Week 8-9)
- **golang-pro**: API implementation
- **api-designer**: API review and documentation
- **code-reviewer**: Final API review

### Phase 8 (Week 9-12)
- **golang-pro**: Optimization
- **code-reviewer**: Test review, final code review
- **debugger**: Integration issues, bug fixes

---

## Critical Path

```
Phase 0 (Architecture)
    ↓
Phase 1 (Foundation)
    ↓
Phase 2 (Parser Components) ─┬─ [PARALLEL: 2a, 2b, 2c, 2d, 2e]
    ↓                         │
Phase 3 (Advanced Parser)     │
    ↓                         │
Phase 5 (Compilation)         │
    ↓                         │
Phase 6 (Engines) ────────────┴─ [PARALLEL: NFA, DFA]
    ↓
Phase 7 (API)
    ↓
Phase 8 (Testing & Optimization)
```

**Note**: Phase 4 (Unicode) runs parallel to Phases 2-3 and integrates at Phase 5.

---

## Risk Mitigation

### High-Risk Areas

1. **Lookbehind Fixed-Length Validation**
   - **Risk**: Complex to validate
   - **Mitigation**: Implement early, extensive testing

2. **Recursion Performance**
   - **Risk**: Stack overflow, poor performance
   - **Mitigation**: Depth limits, iterative implementation where possible

3. **ReDoS Prevention**
   - **Risk**: Pathological patterns cause hangs
   - **Mitigation**: Backtrack limits, timeout enforcement, complexity analysis

4. **Unicode Completeness**
   - **Risk**: Missing or incorrect property data
   - **Mitigation**: Automated generation from official UCD, extensive tests

5. **PCRE2 Compatibility**
   - **Risk**: Subtle semantic differences
   - **Mitigation**: Port PCRE2 test suite, document deviations

### Contingency Plans

- **Behind Schedule**: Defer "Could Have" features (branch reset, script runs, callouts)
- **Performance Issues**: Focus on DFA optimization, add caching layer
- **Complexity Issues**: Simplify bytecode design, reduce optimization passes

---

## Success Metrics

### Completeness
- [ ] All "Must Have" features from PCRE-spec.md implemented
- [ ] 90%+ of "Should Have" features implemented
- [ ] API complete per spec section 3

### Quality
- [ ] 90%+ test coverage
- [ ] Zero critical bugs
- [ ] golangci-lint passes all checks
- [ ] Documentation complete

### Performance
- [ ] DFA engine: > 100 MB/s for simple patterns
- [ ] NFA engine: > 10 MB/s for complex patterns
- [ ] Compilation: < 10μs for typical patterns
- [ ] Memory: < 1KB per compiled pattern

### Compatibility
- [ ] PCRE2 test suite: 90%+ pass rate for implemented features
- [ ] No crashes on fuzzing corpus
- [ ] Handles malformed UTF-8 gracefully

---

## File Structure (Complete)

```
rxp/
├── go.mod
├── go.sum
├── .golangci.yml
├── CLAUDE.md
├── PCRE-spec.md
├── IMPLEMENTATION-PLAN.md (this file)
├── README.md (to be created)
├── LICENSE (to be created)
│
├── rxp.go                          # Public API
├── match.go                        # Match type
├── replace.go                      # Replacement operations
├── split.go                        # Split operations
├── options.go                      # CompileOptions
├── errors.go                       # Public error types
├── doc.go                          # Package documentation
├── examples_test.go                # Runnable examples
├── benchmark_test.go               # Performance benchmarks
├── fuzz_test.go                    # Fuzz tests
│
├── internal/
│   ├── ast/
│   │   ├── ast.go                  # AST node definitions
│   │   ├── visitor.go              # Visitor interface
│   │   └── ast_test.go
│   │
│   ├── lexer/
│   │   ├── lexer.go                # Tokenizer
│   │   ├── token.go                # Token types
│   │   ├── lexer_test.go
│   │   └── token_test.go
│   │
│   ├── parser/
│   │   ├── parser.go               # Main parser
│   │   ├── char_class.go           # Character class parsing
│   │   ├── quantifier.go           # Quantifier parsing
│   │   ├── group.go                # Group parsing
│   │   ├── anchor.go               # Anchor parsing
│   │   ├── assertion.go            # Assertion parsing
│   │   ├── backref.go              # Backreference parsing
│   │   ├── conditional.go          # Conditional parsing
│   │   ├── recursion.go            # Recursion parsing
│   │   ├── backtrack_control.go    # Backtracking verbs
│   │   ├── modifier.go             # Modifier parsing
│   │   ├── comment.go              # Comment handling
│   │   ├── group_tracker.go        # Group numbering
│   │   └── *_test.go               # Tests for each
│   │
│   ├── compiler/
│   │   ├── compiler.go             # AST to bytecode
│   │   ├── optimize.go             # Optimizations
│   │   ├── fixedlength.go          # Fixed-length analysis
│   │   ├── possessify.go           # Auto-possessification
│   │   └── *_test.go
│   │
│   ├── bytecode/
│   │   ├── instruction.go          # Instruction set
│   │   ├── program.go              # Compiled program
│   │   ├── disassemble.go          # Bytecode disassembler (debug)
│   │   └── *_test.go
│   │
│   ├── engine/
│   │   ├── engine.go               # Engine interface
│   │   ├── selector.go             # Engine selection
│   │   ├── nfa/
│   │   │   ├── nfa.go              # NFA implementation
│   │   │   ├── state.go            # NFA states
│   │   │   ├── thread.go           # Execution threads
│   │   │   ├── backtrack.go        # Backtracking
│   │   │   ├── limits.go           # Execution limits
│   │   │   └── *_test.go
│   │   ├── dfa/
│   │   │   ├── dfa.go              # DFA implementation
│   │   │   ├── state.go            # DFA states
│   │   │   ├── builder.go          # DFA construction
│   │   │   └── *_test.go
│   │   └── engine_test.go          # Integration tests
│   │
│   ├── unicode/
│   │   ├── generate/
│   │   │   ├── gen.go              # Code generator
│   │   │   ├── main.go             # Generator main
│   │   │   └── ucd/                # Unicode data files
│   │   ├── property.go             # Property lookup
│   │   ├── case.go                 # Case folding
│   │   ├── grapheme.go             # Grapheme clusters
│   │   ├── tables.go               # Generated tables
│   │   └── *_test.go
│   │
│   ├── errs/
│   │   ├── compile_error.go        # Compile errors
│   │   ├── runtime_error.go        # Runtime errors
│   │   └── errors_test.go
│   │
│   └── util/
│       ├── utf8.go                 # UTF-8 utilities
│       ├── escape.go               # Escape handling
│       └── util_test.go
│
└── testdata/
    ├── patterns.txt                # Test patterns
    ├── corpus/                     # Fuzzing corpus
    └── pcre2_tests/                # PCRE2 test suite
```

---

## Next Steps

1. **Review this plan** with the user
2. **Begin Phase 0**: Launch `architect-reviewer` and `api-designer` agents
3. **Set up project structure**: Create directory hierarchy
4. **Initialize git workflow**: Create feature branches for each phase
5. **Start parallel execution**: As soon as Phase 0 completes, launch multiple agents for Phase 1 and Phase 4

---

## Notes for Autonomous Execution

### Agent Communication

- **Interfaces First**: Phase 0 defines all interfaces that subsequent phases depend on
- **Clear Contracts**: Each component has well-defined inputs/outputs
- **Integration Tests**: Each phase includes integration points testing
- **Documentation**: Each agent documents their implementation decisions

### Quality Gates

Each phase must pass:
1. **Unit tests**: 90%+ coverage
2. **Code review**: golangci-lint passes
3. **Integration tests**: Components work together
4. **Documentation**: godoc complete

### Handling Blockers

If an agent encounters a blocker:
1. Document the issue clearly
2. Propose 2-3 solutions
3. Flag for user review if architectural
4. Continue with parallel work if possible

---

## Appendix: Pattern Complexity Tiers

For testing and optimization, patterns are categorized:

**Tier 1 - Simple** (DFA-compatible):
- Literals: `hello`
- Character classes: `[a-z]+`
- Simple quantifiers: `.*`, `.+`, `.?`
- Anchors: `^abc$`

**Tier 2 - Moderate** (NFA required):
- Capture groups: `(hello) world \1`
- Lookahead: `foo(?=bar)`
- Non-greedy: `.*?`
- Word boundaries: `\bword\b`

**Tier 3 - Complex** (Advanced NFA):
- Lookbehind: `(?<=foo)bar`
- Recursion: `(?R)`
- Conditionals: `(?(1)yes|no)`
- Backtracking control: `(*COMMIT)`

**Tier 4 - Pathological** (ReDoS risk):
- Nested quantifiers: `(a+)+`
- Alternation explosion: `(a|a)*`
- Large backtrack space: `a.*b.*c.*d` on non-matching input

Testing should cover all tiers with emphasis on Tier 4 for safety.

---

*End of Implementation Plan*