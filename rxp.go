package rxp

import (
	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/compiler"
	"github.com/dshills/rxp/internal/engine"
	"github.com/dshills/rxp/internal/parser"
	"github.com/dshills/rxp/internal/selector"
)

// Regexp represents a compiled regular expression.
//
// A Regexp is safe for concurrent use by multiple goroutines.
// The zero value is not usable; use Compile or MustCompile to create instances.
type Regexp struct {
	// pattern is the original pattern string
	pattern string

	// options contains the compilation options
	options CompileOptions

	// limits contains execution limits
	limits ExecutionLimits

	// program is the compiled bytecode
	program *bytecode.Program

	// namedGroups maps group names to indices
	namedGroups map[string]int

	// groupCount is the total number of capture groups (including group 0)
	groupCount int

	// selector chooses the execution engine
	selector selector.Selector
}

// Compile compiles a regular expression pattern with default options.
//
// Returns a CompileError if the pattern is invalid.
//
// Example:
//
//	re, err := rxp.Compile(`\d+`)
//	if err != nil {
//		log.Fatal(err)
//	}
func Compile(pattern string) (*Regexp, error) {
	return CompileWithOptions(pattern, CompileOptions{})
}

// CompileWithOptions compiles a regular expression pattern with the specified options.
//
// Returns a CompileError if the pattern is invalid.
//
// Example:
//
//	opts := rxp.CompileOptions{
//		CaseInsensitive: true,
//		Multiline:       true,
//	}
//	re, err := rxp.CompileWithOptions(`^hello$`, opts)
//	if err != nil {
//		log.Fatal(err)
//	}
func CompileWithOptions(pattern string, options CompileOptions) (*Regexp, error) {
	// Create parser
	p := parser.New()

	// Convert options to parser options
	parserOpts := parser.Options{
		CaseInsensitive: options.CaseInsensitive,
		Multiline:       options.Multiline,
		DotAll:          options.DotAll,
		Extended:        options.Extended,
		ExtraExtended:   options.ExtraExtended,
		Unicode:         options.Unicode,
		UTF:             options.UTF,
		Ungreedy:        options.Ungreedy,
		DupNames:        options.DupNames,
		NoAutoCapture:   options.NoAutoCapture,
	}

	// Parse pattern into AST
	astExpr, err := p.Parse(pattern, parserOpts)
	if err != nil {
		// Convert parser error to CompileError
		if perr, ok := err.(*parser.ParseError); ok {
			return nil, &CompileError{
				Pattern: pattern,
				Offset:  perr.Offset,
				Message: perr.Message,
				Cause:   perr.Cause,
			}
		}
		return nil, &CompileError{
			Pattern: pattern,
			Message: "failed to parse pattern",
			Cause:   err,
		}
	}

	// Create compiler
	c := compiler.New()

	// Get group information from AST
	groupCount, namedGroups := extractGroupInfo(astExpr)

	// Group 0 is always the whole match, so minimum is 1
	if groupCount == 0 {
		groupCount = 1
	}

	// Convert options to compiler options
	compilerOpts := compiler.Options{
		GroupCount:          groupCount,
		NamedGroups:         namedGroups,
		Pattern:             pattern,
		EnableOptimizations: !options.NoAutoPossess && !options.NoStartOptimize,
		AutoPossessify:      !options.NoAutoPossess,
		CaseInsensitive:     options.CaseInsensitive,
		Multiline:           options.Multiline,
		DotAll:              options.DotAll,
		Extended:            options.Extended,
		Unicode:             options.Unicode,
		Ungreedy:            options.Ungreedy,
	}

	// Compile AST to bytecode
	prog, err := c.Compile(astExpr, compilerOpts)
	if err != nil {
		// Convert compiler error to CompileError
		if cerr, ok := err.(*compiler.CompileError); ok {
			return nil, &CompileError{
				Pattern: pattern,
				Message: cerr.Message,
				Cause:   cerr.Cause,
			}
		}
		return nil, &CompileError{
			Pattern: pattern,
			Message: "failed to compile pattern",
			Cause:   err,
		}
	}

	// Set program flags from options
	var flags bytecode.OptionsFlags
	if options.CaseInsensitive {
		flags |= bytecode.FlagCaseInsensitive
	}
	if options.Multiline {
		flags |= bytecode.FlagMultiline
	}
	if options.DotAll {
		flags |= bytecode.FlagDotAll
	}
	prog.Flags = flags

	prog.StartAnchored = options.Anchored

	// Create regexp
	re := &Regexp{
		pattern:     pattern,
		options:     options,
		limits:      DefaultLimits(),
		program:     prog,
		namedGroups: namedGroups,
		groupCount:  groupCount,
		selector:    selector.New(),
	}

	return re, nil
}

// MustCompile compiles a regular expression pattern, panicking if it fails.
//
// This is useful for patterns that are known to be valid at compile time.
//
// Example:
//
//	var emailPattern = rxp.MustCompile(`\w+@\w+\.\w+`)
func MustCompile(pattern string) *Regexp {
	re, err := Compile(pattern)
	if err != nil {
		panic(err)
	}
	return re
}

// Pattern returns the original pattern string.
func (r *Regexp) Pattern() string {
	return r.pattern
}

// Options returns a copy of the compilation options.
func (r *Regexp) Options() CompileOptions {
	return r.options
}

// SetLimits sets the execution limits for this regexp.
//
// This can be called after compilation to adjust limits based on
// runtime requirements.
func (r *Regexp) SetLimits(limits ExecutionLimits) {
	r.limits = limits
}

// Limits returns a copy of the current execution limits.
func (r *Regexp) Limits() ExecutionLimits {
	return r.limits
}

// Match tests whether the pattern matches anywhere in the text.
//
// Returns true if at least one match is found, false otherwise.
//
// Example:
//
//	if re.Match("hello 123 world") {
//		fmt.Println("matched!")
//	}
func (r *Regexp) Match(text string) bool {
	return r.MatchBytes([]byte(text))
}

// MatchBytes tests whether the pattern matches anywhere in the byte slice.
//
// Returns true if at least one match is found, false otherwise.
func (r *Regexp) MatchBytes(text []byte) bool {
	// Create input
	input := engine.NewBytesInput(text)

	// Select engine
	eng := r.selector.SelectEngine(r.program)

	// Convert limits
	limits := r.convertLimits()

	// Try to match at position 0 first if anchored
	if r.program.StartAnchored {
		result, err := eng.ExecuteAt(r.program, input, 0, limits)
		if err != nil {
			return false
		}
		return result != nil
	}

	// Try matching at each position
	inputLen := input.Len()
	for pos := 0; pos < inputLen; pos++ {
		result, err := eng.ExecuteAt(r.program, input, pos, limits)
		if err != nil {
			return false
		}
		if result != nil {
			return true
		}
	}

	return false
}

// FindMatch finds the first match of the pattern in the text.
//
// Returns nil if no match is found.
//
// Example:
//
//	match := re.FindMatch("hello 123 world")
//	if match != nil {
//		fmt.Println("Found:", match.Text())
//	}
func (r *Regexp) FindMatch(text string) *Match {
	return r.FindMatchBytes([]byte(text))
}

// FindMatchBytes finds the first match of the pattern in the byte slice.
//
// Returns nil if no match is found.
func (r *Regexp) FindMatchBytes(text []byte) *Match {
	// Create input
	input := engine.NewBytesInput(text)

	// Select engine
	eng := r.selector.SelectEngine(r.program)

	// Convert limits
	limits := r.convertLimits()

	// Try to match at position 0 first if anchored
	if r.program.StartAnchored {
		result, err := eng.ExecuteAt(r.program, input, 0, limits)
		if err != nil {
			return nil
		}
		if result != nil {
			return r.convertMatch(result, string(text))
		}
		return nil
	}

	// Try matching at each position
	inputLen := input.Len()
	for pos := 0; pos < inputLen; pos++ {
		result, err := eng.ExecuteAt(r.program, input, pos, limits)
		if err != nil {
			return nil
		}
		if result != nil {
			return r.convertMatch(result, string(text))
		}
	}

	return nil
}

// FindAllMatches finds all non-overlapping matches of the pattern.
//
// If n >= 0, returns at most n matches. If n < 0, returns all matches.
//
// Example:
//
//	matches := re.FindAllMatches("one 1 two 2 three 3", -1)
//	for _, match := range matches {
//		fmt.Println(match.Text())
//	}
func (r *Regexp) FindAllMatches(text string, n int) []*Match {
	return r.FindAllMatchesBytes([]byte(text), n)
}

// FindAllMatchesBytes finds all non-overlapping matches in the byte slice.
//
// If n >= 0, returns at most n matches. If n < 0, returns all matches.
func (r *Regexp) FindAllMatchesBytes(text []byte, n int) []*Match {
	// Create input
	input := engine.NewBytesInput(text)

	// Select engine
	eng := r.selector.SelectEngine(r.program)

	// Convert limits
	limits := r.convertLimits()

	matches := []*Match{}
	textStr := string(text)
	pos := 0
	inputLen := input.Len()

	for pos < inputLen {
		// Try matching at current position
		result, err := eng.ExecuteAt(r.program, input, pos, limits)
		if err != nil {
			break
		}

		if result == nil || len(result.Groups) == 0 {
			pos++
			continue
		}

		// Convert to Match
		match := r.convertMatch(result, textStr)
		if match == nil {
			pos++
			continue
		}

		matches = append(matches, match)

		// Check if we've reached the limit
		if n > 0 && len(matches) >= n {
			break
		}

		// Move past the match (non-overlapping)
		if result.Groups[0].End > pos {
			pos = result.Groups[0].End
		} else {
			// Zero-length match, move forward one position
			pos++
		}
	}

	return matches
}

// Replace replaces the first match with the replacement string.
//
// The replacement string can contain $n or ${n} for captured groups.
//
// Example:
//
//	result := re.Replace("hello world", "goodbye")
func (r *Regexp) Replace(text, replacement string) string {
	match := r.FindMatch(text)
	if match == nil {
		return text
	}

	// Expand replacement template
	expanded := r.expandReplacement(match, replacement)

	// Build result
	return text[:match.Start()] + expanded + text[match.End():]
}

// ReplaceBytes replaces the first match in the byte slice.
func (r *Regexp) ReplaceBytes(text []byte, replacement []byte) []byte {
	textStr := string(text)
	replacementStr := string(replacement)
	result := r.Replace(textStr, replacementStr)
	return []byte(result)
}

// ReplaceAll replaces all non-overlapping matches with the replacement string.
//
// The replacement string can contain $n or ${n} for captured groups.
//
// Example:
//
//	result := re.ReplaceAll("1 2 3", "X")
//	// result: "X X X"
func (r *Regexp) ReplaceAll(text, replacement string) string {
	matches := r.FindAllMatches(text, -1)
	if len(matches) == 0 {
		return text
	}

	// Build result from back to front to avoid position adjustments
	result := text
	for i := len(matches) - 1; i >= 0; i-- {
		match := matches[i]
		expanded := r.expandReplacement(match, replacement)
		result = result[:match.Start()] + expanded + result[match.End():]
	}

	return result
}

// ReplaceAllBytes replaces all matches in the byte slice.
func (r *Regexp) ReplaceAllBytes(text []byte, replacement []byte) []byte {
	textStr := string(text)
	replacementStr := string(replacement)
	result := r.ReplaceAll(textStr, replacementStr)
	return []byte(result)
}

// ReplaceFunc replaces the first match using a callback function.
//
// The function receives the Match and returns the replacement string.
//
// Example:
//
//	result := re.ReplaceFunc("hello 123", func(m *Match) string {
//		return "[" + m.Text() + "]"
//	})
func (r *Regexp) ReplaceFunc(text string, fn func(*Match) string) string {
	match := r.FindMatch(text)
	if match == nil {
		return text
	}

	replacement := fn(match)
	return text[:match.Start()] + replacement + text[match.End():]
}

// ReplaceFuncBytes replaces the first match in the byte slice using a callback.
func (r *Regexp) ReplaceFuncBytes(text []byte, fn func(*Match) []byte) []byte {
	textStr := string(text)
	result := r.ReplaceFunc(textStr, func(m *Match) string {
		return string(fn(m))
	})
	return []byte(result)
}

// ReplaceAllFunc replaces all matches using a callback function.
//
// The function receives each Match and returns the replacement string.
//
// Example:
//
//	result := re.ReplaceAllFunc("1 2 3", func(m *Match) string {
//		return "[" + m.Text() + "]"
//	})
//	// result: "[1] [2] [3]"
func (r *Regexp) ReplaceAllFunc(text string, fn func(*Match) string) string {
	matches := r.FindAllMatches(text, -1)
	if len(matches) == 0 {
		return text
	}

	// Build result from back to front to avoid position adjustments
	result := text
	for i := len(matches) - 1; i >= 0; i-- {
		match := matches[i]
		replacement := fn(match)
		result = result[:match.Start()] + replacement + result[match.End():]
	}

	return result
}

// ReplaceAllFuncBytes replaces all matches in the byte slice using a callback.
func (r *Regexp) ReplaceAllFuncBytes(text []byte, fn func(*Match) []byte) []byte {
	textStr := string(text)
	result := r.ReplaceAllFunc(textStr, func(m *Match) string {
		return string(fn(m))
	})
	return []byte(result)
}

// Split splits the text at each match of the pattern.
//
// If n >= 0, returns at most n substrings. If n < 0, returns all substrings.
//
// Example:
//
//	parts := re.Split("a,b,c,d", -1)
//	// parts: ["a", "b", "c", "d"]
func (r *Regexp) Split(text string, n int) []string {
	matches := r.FindAllMatches(text, n-1)

	// If no matches, return the whole text
	if len(matches) == 0 {
		return []string{text}
	}

	// Build result
	parts := []string{}
	lastEnd := 0

	for _, match := range matches {
		// Add the text before the match
		parts = append(parts, text[lastEnd:match.Start()])
		lastEnd = match.End()

		// Check limit
		if n > 0 && len(parts) >= n-1 {
			break
		}
	}

	// Add remaining text
	parts = append(parts, text[lastEnd:])

	return parts
}

// SplitBytes splits the byte slice at each match of the pattern.
//
// If n >= 0, returns at most n substrings. If n < 0, returns all substrings.
func (r *Regexp) SplitBytes(text []byte, n int) [][]byte {
	textStr := string(text)
	parts := r.Split(textStr, n)
	result := make([][]byte, len(parts))
	for i, part := range parts {
		result[i] = []byte(part)
	}
	return result
}

// GroupCount returns the number of capture groups in the pattern.
//
// This includes group 0 (the entire match), so the minimum value is 1.
func (r *Regexp) GroupCount() int {
	return r.groupCount
}

// GroupNames returns the names of all named capture groups.
//
// The order is unspecified. Returns an empty slice if there are no named groups.
func (r *Regexp) GroupNames() []string {
	names := make([]string, 0, len(r.namedGroups))
	for name := range r.namedGroups {
		names = append(names, name)
	}
	return names
}

// GroupIndex returns the index of a named capture group.
//
// Returns -1 if no group with that name exists.
func (r *Regexp) GroupIndex(name string) int {
	if idx, ok := r.namedGroups[name]; ok {
		return idx
	}
	return -1
}

// String returns the pattern string.
//
// This implements fmt.Stringer for convenient printing.
func (r *Regexp) String() string {
	return r.pattern
}

// Helper methods

// convertLimits converts ExecutionLimits to engine.Limits
func (r *Regexp) convertLimits() engine.Limits {
	return engine.Limits{
		MaxBacktrackDepth: r.limits.MaxBacktrackDepth,
		MaxRecursionDepth: r.limits.MaxRecursionDepth,
		MatchTimeout:      r.limits.MatchTimeout,
		MaxMemoryUsage:    r.limits.MaxMemoryUsage,
		MaxMatchLength:    r.limits.MaxMatchLength,
	}
}

// convertMatch converts engine.MatchResult to Match
func (r *Regexp) convertMatch(result *engine.MatchResult, subject string) *Match {
	if result == nil || len(result.Groups) == 0 {
		return nil
	}

	// Convert groups
	groups := make([]Group, len(result.Groups))
	for i, g := range result.Groups {
		groups[i] = NewGroup(g.Start, g.End, subject)
	}

	return NewMatch(subject, groups, r.namedGroups)
}

// expandReplacement expands $n and ${n} in the replacement string
func (r *Regexp) expandReplacement(match *Match, replacement string) string {
	result := ""
	i := 0
	for i < len(replacement) {
		if replacement[i] == '$' {
			if i+1 < len(replacement) {
				if replacement[i+1] == '$' {
					// $$ -> $
					result += "$"
					i += 2
					continue
				}

				if replacement[i+1] >= '0' && replacement[i+1] <= '9' {
					// $n
					groupNum := int(replacement[i+1] - '0')
					if g, ok := match.Group(groupNum); ok && g.IsSet() {
						result += g.Text()
					}
					i += 2
					continue
				}

				if replacement[i+1] == '{' {
					// ${name} or ${n}
					end := i + 2
					for end < len(replacement) && replacement[end] != '}' {
						end++
					}
					if end < len(replacement) {
						name := replacement[i+2 : end]
						// Try as number first
						if len(name) == 1 && name[0] >= '0' && name[0] <= '9' {
							groupNum := int(name[0] - '0')
							if g, ok := match.Group(groupNum); ok && g.IsSet() {
								result += g.Text()
							}
						} else {
							// Try as named group
							if g, ok := match.Named(name); ok && g.IsSet() {
								result += g.Text()
							}
						}
						i = end + 1
						continue
					}
				}
			}
		}

		result += string(replacement[i])
		i++
	}

	return result
}

// extractGroupInfo extracts group count and named groups from AST by traversing the expression tree.
func extractGroupInfo(expr ast.Expr) (int, map[string]int) {
	groupCount := 0
	namedGroups := make(map[string]int)

	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		if e == nil {
			return
		}
		switch n := e.(type) {
		case *ast.Group:
			// Only count capturing and named groups
			if n.Type == ast.GroupCapture || n.Type == ast.GroupNamed {
				groupCount++
				if n.Name != "" {
					namedGroups[n.Name] = groupCount
				}
			}
			// Recursively walk the group's expression
			walk(n.Expr)

		case *ast.Quantifier:
			walk(n.Expr)

		case *ast.Alternation:
			for _, alt := range n.Alternatives {
				walk(alt)
			}

		case *ast.Concat:
			for _, expr := range n.Exprs {
				walk(expr)
			}

		case *ast.Assertion:
			walk(n.Expr)

		case *ast.Conditional:
			walk(n.TrueExpr)
			if n.FalseExpr != nil {
				walk(n.FalseExpr)
			}

		case *ast.BranchReset:
			walk(n.Expr)

		case *ast.Modifier:
			if n.Expr != nil {
				walk(n.Expr)
			}
		}
	}

	walk(expr)
	return groupCount, namedGroups
}
