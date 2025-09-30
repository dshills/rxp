// Package rxp provides PCRE2-compliant regular expression pattern matching.
//
// This package implements PCRE (Perl Compatible Regular Expressions) version 2
// syntax and semantics, providing comprehensive pattern matching capabilities
// with full Unicode support, high performance, and an idiomatic Go API.
//
// # Basic Usage
//
// Compile a pattern and match against text:
//
//	re, err := rxp.Compile(`\d+`)
//	if err != nil {
//		log.Fatal(err)
//	}
//	if re.Match("hello 123 world") {
//		fmt.Println("matched!")
//	}
//
// # Capture Groups
//
// Extract captured groups from matches:
//
//	re := rxp.MustCompile(`(\w+)@(\w+\.\w+)`)
//	match := re.FindMatch("user@example.com")
//	if match != nil {
//		fmt.Println("Username:", match.Group(1).Text)
//		fmt.Println("Domain:", match.Group(2).Text)
//	}
//
// # Named Groups
//
// Use named capture groups for clearer code:
//
//	re := rxp.MustCompile(`(?<name>\w+):(?<value>\d+)`)
//	match := re.FindMatch("count:42")
//	if match != nil {
//		name, _ := match.Named("name")
//		value, _ := match.Named("value")
//		fmt.Printf("%s = %s\n", name.Text, value.Text)
//	}
//
// # Compile Options
//
// Control pattern behavior with compile options:
//
//	opts := rxp.CompileOptions{
//		CaseInsensitive: true,
//		Multiline:       true,
//		Unicode:         true,
//	}
//	re, err := rxp.CompileWithOptions(`^hello$`, opts)
//
// # Pattern Replacement
//
// Replace matched patterns:
//
//	re := rxp.MustCompile(`\d+`)
//	result := re.ReplaceAll("I have 5 apples and 3 oranges", "X")
//	// result: "I have X apples and X oranges"
//
// # Advanced Features
//
// This package supports advanced PCRE2 features including:
//   - Lookahead and lookbehind assertions
//   - Atomic groups and possessive quantifiers
//   - Conditional patterns
//   - Recursion and subroutines
//   - Backtracking control verbs
//   - Unicode property matching
//   - Multiple execution modes (DFA and NFA)
//
// # Performance
//
// The package automatically selects between DFA (deterministic finite automaton)
// and NFA (non-deterministic finite automaton) execution engines based on
// pattern complexity. Simple patterns use the faster DFA engine, while complex
// patterns requiring backtracking use the more capable NFA engine.
//
// # Security
//
// To prevent Regular Expression Denial of Service (ReDoS) attacks, the package
// provides configurable execution limits:
//
//	limits := rxp.ExecutionLimits{
//		MaxBacktrackDepth: 10000,
//		MaxRecursionDepth: 100,
//		MatchTimeout:      time.Second,
//	}
//	re.SetLimits(limits)
//
// # Unicode Support
//
// Full Unicode 15.0+ support is provided, including:
//   - Unicode property matching: \p{Lu}, \p{Script=Greek}
//   - Case-insensitive matching with Unicode case folding
//   - Grapheme cluster support
//   - All Unicode general categories, scripts, and blocks
//
// # Error Handling
//
// Compilation errors provide detailed information including the pattern,
// the offset where the error occurred, and a descriptive message:
//
//	re, err := rxp.Compile(`(?<invalid>`)
//	if err != nil {
//		if compileErr, ok := err.(*rxp.CompileError); ok {
//			fmt.Printf("Error at position %d: %s\n",
//				compileErr.Offset, compileErr.Message)
//		}
//	}
//
// # Compatibility
//
// While this package aims for PCRE2 compatibility, there are some differences
// from the standard Go regexp package and the C PCRE2 library. See the
// documentation for specific features and behavior.
//
// # PCRE2 Syntax Summary
//
// Metacharacters:
//
//	.        any character except newline (unless DOTALL mode)
//	\d \D    digit / non-digit
//	\w \W    word character / non-word character
//	\s \S    whitespace / non-whitespace
//	\h \H    horizontal whitespace / non-horizontal whitespace
//	\v \V    vertical whitespace / non-vertical whitespace
//	\N       non-newline character
//	\R       any Unicode newline sequence
//
// Quantifiers:
//   - 0 or more (greedy)
//   - 1 or more (greedy)
//     ?        0 or 1 (greedy)
//     {n,m}    between n and m (greedy)
//     *?       0 or more (lazy)
//     +?       1 or more (lazy)
//     ??       0 or 1 (lazy)
//     *+       0 or more (possessive)
//     ++       1 or more (possessive)
//
// Anchors:
//
//	^        start of string (or line in multiline mode)
//	$        end of string (or line in multiline mode)
//	\A       absolute start of string
//	\Z       absolute end of string (before final newline)
//	\z       absolute end of string
//	\b       word boundary
//	\B       non-word boundary
//	\G       first matching position
//
// Groups:
//
//	(...)           capturing group
//	(?:...)         non-capturing group
//	(?<name>...)    named capturing group
//	(?>...)         atomic group (no backtracking)
//
// Assertions:
//
//	(?=...)         positive lookahead
//	(?!...)         negative lookahead
//	(?<=...)        positive lookbehind
//	(?<!...)        negative lookbehind
//
// Backreferences:
//
//	\1 \2 ...       numeric backreference
//	\k<name>        named backreference
//
// Character Classes:
//
//	[abc]           character class
//	[^abc]          negated character class
//	[a-z]           range
//	[[:alpha:]]     POSIX character class
//	[\p{Lu}]        Unicode property
//
// Modifiers:
//
//	(?i)            case-insensitive
//	(?m)            multiline mode
//	(?s)            dotall mode
//	(?x)            extended mode (ignore whitespace)
//
// For complete syntax documentation, see PCRE-spec.md in the repository.
package rxp
