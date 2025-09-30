package main

import (
	"fmt"
	"log"

	"github.com/dshills/rxp"
)

func main() {
	// Example 1: Simple literal matching
	fmt.Println("=== Example 1: Simple Matching ===")
	re1, err := rxp.Compile("hello")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Pattern: %s\n", re1)
	fmt.Printf("Match 'hello world': %v\n", re1.Match("hello world"))
	fmt.Printf("Match 'goodbye': %v\n\n", re1.Match("goodbye"))

	// Example 2: Finding matches
	fmt.Println("=== Example 2: Finding Matches ===")
	re2, err := rxp.Compile(`\d+`)
	if err != nil {
		log.Fatal(err)
	}

	text := "I have 3 cats and 12 dogs"
	match := re2.FindMatch(text)
	if match != nil {
		fmt.Printf("First number found: %s at position [%d:%d]\n",
			match.Text(), match.Start(), match.End())
	}

	matches := re2.FindAllMatches(text, -1)
	fmt.Printf("All numbers: ")
	for i, m := range matches {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(m.Text())
	}
	fmt.Println()
	fmt.Println()

	// Example 3: Capture groups
	fmt.Println("=== Example 3: Capture Groups ===")
	re3, err := rxp.Compile(`(\w+)@(\w+\.\w+)`)
	if err != nil {
		log.Fatal(err)
	}

	email := "user@example.com"
	match = re3.FindMatch(email)
	if match != nil {
		fmt.Printf("Email: %s\n", match.Text())
		if g, ok := match.Group(1); ok {
			fmt.Printf("Username: %s\n", g.Text())
		}
		if g, ok := match.Group(2); ok {
			fmt.Printf("Domain: %s\n", g.Text())
		}
	}
	fmt.Println()

	// Example 4: Named groups
	fmt.Println("=== Example 4: Named Groups ===")
	re4, err := rxp.Compile(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})`)
	if err != nil {
		log.Fatal(err)
	}

	date := "2025-09-30"
	match = re4.FindMatch(date)
	if match != nil {
		fmt.Printf("Date: %s\n", match.Text())
		if g, ok := match.Named("year"); ok {
			fmt.Printf("Year: %s\n", g.Text())
		}
		if g, ok := match.Named("month"); ok {
			fmt.Printf("Month: %s\n", g.Text())
		}
		if g, ok := match.Named("day"); ok {
			fmt.Printf("Day: %s\n", g.Text())
		}
	}
	fmt.Println()

	// Example 5: Case-insensitive matching
	fmt.Println("=== Example 5: Case-Insensitive ===")
	re5, err := rxp.CompileWithOptions("hello", rxp.CompileOptions{
		CaseInsensitive: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Match 'HELLO': %v\n", re5.Match("HELLO"))
	fmt.Printf("Match 'HeLLo': %v\n", re5.Match("HeLLo"))
	fmt.Println()

	// Example 6: Replace operations
	fmt.Println("=== Example 6: Replace ===")
	re6, err := rxp.Compile(`\d+`)
	if err != nil {
		log.Fatal(err)
	}

	result := re6.Replace("I have 3 cats", "X")
	fmt.Printf("Replace first: %s\n", result)

	result = re6.ReplaceAll("I have 3 cats and 12 dogs", "X")
	fmt.Printf("Replace all: %s\n", result)
}
