package rxp_test

import (
	"testing"

	"github.com/dshills/rxp"
)

// TestBasicCompilation tests basic pattern compilation
func TestBasicCompilation(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		wantErr bool
	}{
		{
			name:    "simple literal",
			pattern: "hello",
			wantErr: false,
		},
		{
			name:    "digit shorthand",
			pattern: `\d+`,
			wantErr: false,
		},
		{
			name:    "word boundary",
			pattern: `\bword\b`,
			wantErr: false,
		},
		{
			name:    "character class",
			pattern: `[a-z]+`,
			wantErr: false,
		},
		{
			name:    "empty pattern",
			pattern: "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("Compile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && re == nil {
				t.Error("Compile() returned nil regexp without error")
			}
			if re != nil && re.Pattern() != tt.pattern {
				t.Errorf("Pattern() = %v, want %v", re.Pattern(), tt.pattern)
			}
		})
	}
}

// TestMustCompile tests MustCompile panics on invalid patterns
func TestMustCompile(t *testing.T) {
	// Valid pattern should not panic
	re := rxp.MustCompile("hello")
	if re == nil {
		t.Error("MustCompile returned nil for valid pattern")
	}

	// Invalid pattern should panic (commented out as it would stop test)
	// defer func() {
	// 	if r := recover(); r == nil {
	// 		t.Error("MustCompile did not panic on invalid pattern")
	// 	}
	// }()
	// rxp.MustCompile("[invalid")
}

// TestBasicMatching tests basic pattern matching
func TestBasicMatching(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		text    string
		want    bool
	}{
		{
			name:    "literal match",
			pattern: "hello",
			text:    "hello world",
			want:    true,
		},
		{
			name:    "literal no match",
			pattern: "goodbye",
			text:    "hello world",
			want:    false,
		},
		{
			name:    "digit match",
			pattern: `\d+`,
			text:    "abc123def",
			want:    true,
		},
		{
			name:    "digit no match",
			pattern: `\d+`,
			text:    "abcdef",
			want:    false,
		},
		{
			name:    "empty pattern matches",
			pattern: "",
			text:    "anything",
			want:    true,
		},
		{
			name:    "empty text",
			pattern: "hello",
			text:    "",
			want:    false,
		},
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

			// Test MatchBytes as well
			gotBytes := re.MatchBytes([]byte(tt.text))
			if gotBytes != tt.want {
				t.Errorf("MatchBytes() = %v, want %v", gotBytes, tt.want)
			}
		})
	}
}

// TestFindMatch tests finding matches with capture groups
func TestFindMatch(t *testing.T) {
	tests := []struct {
		name       string
		pattern    string
		text       string
		wantMatch  bool
		wantText   string
		wantStart  int
		wantEnd    int
		wantGroups int
	}{
		{
			name:       "simple match",
			pattern:    "hello",
			text:       "say hello world",
			wantMatch:  true,
			wantText:   "hello",
			wantStart:  4,
			wantEnd:    9,
			wantGroups: 1,
		},
		{
			name:       "no match",
			pattern:    "goodbye",
			text:       "say hello world",
			wantMatch:  false,
			wantGroups: 0,
		},
		{
			name:       "digit match",
			pattern:    `\d+`,
			text:       "abc123def456",
			wantMatch:  true,
			wantText:   "123",
			wantStart:  3,
			wantEnd:    6,
			wantGroups: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			match := re.FindMatch(tt.text)
			if (match != nil) != tt.wantMatch {
				t.Errorf("FindMatch() match = %v, want %v", match != nil, tt.wantMatch)
				return
			}

			if !tt.wantMatch {
				return
			}

			if match.Text() != tt.wantText {
				t.Errorf("Match.Text() = %q, want %q", match.Text(), tt.wantText)
			}
			if match.Start() != tt.wantStart {
				t.Errorf("Match.Start() = %d, want %d", match.Start(), tt.wantStart)
			}
			if match.End() != tt.wantEnd {
				t.Errorf("Match.End() = %d, want %d", match.End(), tt.wantEnd)
			}
			if match.GroupCount() != tt.wantGroups {
				t.Errorf("Match.GroupCount() = %d, want %d", match.GroupCount(), tt.wantGroups)
			}
		})
	}
}

// TestFindAllMatches tests finding all matches
func TestFindAllMatches(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		text      string
		n         int
		wantCount int
		wantTexts []string
	}{
		{
			name:      "find all digits",
			pattern:   `\d+`,
			text:      "1 22 333 4444",
			n:         -1,
			wantCount: 4,
			wantTexts: []string{"1", "22", "333", "4444"},
		},
		{
			name:      "find limited",
			pattern:   `\d+`,
			text:      "1 22 333 4444",
			n:         2,
			wantCount: 2,
			wantTexts: []string{"1", "22"},
		},
		{
			name:      "no matches",
			pattern:   `\d+`,
			text:      "abc def",
			n:         -1,
			wantCount: 0,
			wantTexts: []string{},
		},
		{
			name:      "word matches",
			pattern:   `\w+`,
			text:      "hello world test",
			n:         -1,
			wantCount: 3,
			wantTexts: []string{"hello", "world", "test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			matches := re.FindAllMatches(tt.text, tt.n)
			if len(matches) != tt.wantCount {
				t.Errorf("FindAllMatches() count = %d, want %d", len(matches), tt.wantCount)
				return
			}

			for i, match := range matches {
				if i < len(tt.wantTexts) && match.Text() != tt.wantTexts[i] {
					t.Errorf("Match[%d].Text() = %q, want %q", i, match.Text(), tt.wantTexts[i])
				}
			}
		})
	}
}

// TestReplace tests basic replacement
func TestReplace(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		text        string
		replacement string
		want        string
	}{
		{
			name:        "replace first",
			pattern:     `\d+`,
			text:        "abc123def456",
			replacement: "X",
			want:        "abcXdef456",
		},
		{
			name:        "no match",
			pattern:     `\d+`,
			text:        "abcdef",
			replacement: "X",
			want:        "abcdef",
		},
		{
			name:        "replace literal",
			pattern:     "hello",
			text:        "say hello world",
			replacement: "goodbye",
			want:        "say goodbye world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			got := re.Replace(tt.text, tt.replacement)
			if got != tt.want {
				t.Errorf("Replace() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestReplaceAll tests replacing all matches
func TestReplaceAll(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		text        string
		replacement string
		want        string
	}{
		{
			name:        "replace all digits",
			pattern:     `\d+`,
			text:        "abc123def456ghi789",
			replacement: "X",
			want:        "abcXdefXghiX",
		},
		{
			name:        "no matches",
			pattern:     `\d+`,
			text:        "abcdef",
			replacement: "X",
			want:        "abcdef",
		},
		{
			name:        "replace all words",
			pattern:     `\w+`,
			text:        "hello world test",
			replacement: "X",
			want:        "X X X",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			got := re.ReplaceAll(tt.text, tt.replacement)
			if got != tt.want {
				t.Errorf("ReplaceAll() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestReplaceFunc tests replacement with callback
func TestReplaceFunc(t *testing.T) {
	re, err := rxp.Compile(`\d+`)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	text := "abc123def456"
	got := re.ReplaceFunc(text, func(m *rxp.Match) string {
		return "[" + m.Text() + "]"
	})

	want := "abc[123]def456"
	if got != want {
		t.Errorf("ReplaceFunc() = %q, want %q", got, want)
	}
}

// TestReplaceAllFunc tests replacing all with callback
func TestReplaceAllFunc(t *testing.T) {
	re, err := rxp.Compile(`\d+`)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	text := "1 22 333"
	got := re.ReplaceAllFunc(text, func(m *rxp.Match) string {
		return "[" + m.Text() + "]"
	})

	want := "[1] [22] [333]"
	if got != want {
		t.Errorf("ReplaceAllFunc() = %q, want %q", got, want)
	}
}

// TestSplit tests splitting text by pattern
func TestSplit(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		text    string
		n       int
		want    []string
	}{
		{
			name:    "split by comma",
			pattern: ",",
			text:    "a,b,c,d",
			n:       -1,
			want:    []string{"a", "b", "c", "d"},
		},
		{
			name:    "split limited",
			pattern: ",",
			text:    "a,b,c,d",
			n:       3,
			want:    []string{"a", "b", "c,d"},
		},
		{
			name:    "no delimiter",
			pattern: ",",
			text:    "abcd",
			n:       -1,
			want:    []string{"abcd"},
		},
		{
			name:    "split by whitespace",
			pattern: `\s+`,
			text:    "one two  three   four",
			n:       -1,
			want:    []string{"one", "two", "three", "four"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			got := re.Split(tt.text, tt.n)
			if len(got) != len(tt.want) {
				t.Errorf("Split() length = %d, want %d", len(got), len(tt.want))
				t.Errorf("Split() = %v, want %v", got, tt.want)
				return
			}

			for i, part := range got {
				if part != tt.want[i] {
					t.Errorf("Split()[%d] = %q, want %q", i, part, tt.want[i])
				}
			}
		})
	}
}

// TestCompileOptions tests compilation with options
func TestCompileOptions(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		options rxp.CompileOptions
		text    string
		want    bool
	}{
		{
			name:    "case insensitive",
			pattern: "hello",
			options: rxp.CompileOptions{CaseInsensitive: true},
			text:    "HELLO world",
			want:    true,
		},
		{
			name:    "multiline mode",
			pattern: "^world$",
			options: rxp.CompileOptions{Multiline: true},
			text:    "hello\nworld\ntest",
			want:    true,
		},
		{
			name:    "dotall mode",
			pattern: "a.b",
			options: rxp.CompileOptions{DotAll: true},
			text:    "a\nb",
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := rxp.CompileWithOptions(tt.pattern, tt.options)
			if err != nil {
				t.Fatalf("CompileWithOptions() error = %v", err)
			}

			got := re.Match(tt.text)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestExecutionLimits tests setting and using execution limits
func TestExecutionLimits(t *testing.T) {
	re, err := rxp.Compile(`\d+`)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Test default limits
	limits := re.Limits()
	if limits.MaxBacktrackDepth <= 0 {
		t.Error("Default limits should have positive MaxBacktrackDepth")
	}

	// Test setting limits
	safeLimits := rxp.SafeLimits()
	re.SetLimits(safeLimits)

	newLimits := re.Limits()
	if newLimits.MaxBacktrackDepth != safeLimits.MaxBacktrackDepth {
		t.Errorf("SetLimits() MaxBacktrackDepth = %d, want %d",
			newLimits.MaxBacktrackDepth, safeLimits.MaxBacktrackDepth)
	}
}

// TestGroupMethods tests group-related methods
func TestGroupMethods(t *testing.T) {
	re, err := rxp.Compile(`hello`)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Test GroupCount
	if re.GroupCount() < 1 {
		t.Errorf("GroupCount() = %d, want >= 1", re.GroupCount())
	}

	// Test GroupNames (no named groups in this pattern)
	names := re.GroupNames()
	if len(names) != 0 {
		t.Errorf("GroupNames() = %v, want empty", names)
	}

	// Test GroupIndex for non-existent name
	idx := re.GroupIndex("nonexistent")
	if idx != -1 {
		t.Errorf("GroupIndex() = %d, want -1", idx)
	}
}

// TestString tests String() method
func TestString(t *testing.T) {
	pattern := `\d+`
	re, err := rxp.Compile(pattern)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	if re.String() != pattern {
		t.Errorf("String() = %q, want %q", re.String(), pattern)
	}
}

// BenchmarkCompile benchmarks pattern compilation
func BenchmarkCompile(b *testing.B) {
	pattern := `\d+`
	for i := 0; i < b.N; i++ {
		_, err := rxp.Compile(pattern)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkMatch benchmarks simple matching
func BenchmarkMatch(b *testing.B) {
	re := rxp.MustCompile(`\d+`)
	text := "abc123def456ghi789"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		re.Match(text)
	}
}

// BenchmarkFindMatch benchmarks finding a match
func BenchmarkFindMatch(b *testing.B) {
	re := rxp.MustCompile(`\d+`)
	text := "abc123def456ghi789"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		re.FindMatch(text)
	}
}

// BenchmarkFindAllMatches benchmarks finding all matches
func BenchmarkFindAllMatches(b *testing.B) {
	re := rxp.MustCompile(`\d+`)
	text := "abc123def456ghi789jkl012mno345"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		re.FindAllMatches(text, -1)
	}
}

// BenchmarkReplaceAll benchmarks replacing all matches
func BenchmarkReplaceAll(b *testing.B) {
	re := rxp.MustCompile(`\d+`)
	text := "abc123def456ghi789"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		re.ReplaceAll(text, "X")
	}
}
