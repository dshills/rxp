package main

import (
	"fmt"
	"log"

	"github.com/dshills/rxp"
)

// Common validation patterns
var (
	emailPattern    = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	phonePattern    = `^\+?1?\d{9,15}$`
	urlPattern      = `^https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(/.*)?$`
	ipv4Pattern     = `^(\d{1,3}\.){3}\d{1,3}$`
	passwordPattern = `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)[a-zA-Z\d]{8,}$`
)

func main() {
	// Email validation
	fmt.Println("=== Email Validation ===")
	emailRe, err := rxp.Compile(emailPattern)
	if err != nil {
		log.Fatal(err)
	}

	emails := []string{
		"user@example.com",
		"test.user+tag@example.co.uk",
		"invalid@",
		"@example.com",
	}

	for _, email := range emails {
		valid := emailRe.Match(email)
		fmt.Printf("%-30s %v\n", email, valid)
	}
	fmt.Println()

	// Phone number validation
	fmt.Println("=== Phone Number Validation ===")
	phoneRe, err := rxp.Compile(phonePattern)
	if err != nil {
		log.Fatal(err)
	}

	phones := []string{
		"+1234567890",
		"1234567890",
		"+123456789012345",
		"123",
		"abc123",
	}

	for _, phone := range phones {
		valid := phoneRe.Match(phone)
		fmt.Printf("%-20s %v\n", phone, valid)
	}
	fmt.Println()

	// URL validation
	fmt.Println("=== URL Validation ===")
	urlRe, err := rxp.Compile(urlPattern)
	if err != nil {
		log.Fatal(err)
	}

	urls := []string{
		"https://example.com",
		"http://sub.example.com/path",
		"https://example.com/path?query=value",
		"ftp://example.com",
		"not-a-url",
	}

	for _, url := range urls {
		valid := urlRe.Match(url)
		fmt.Printf("%-40s %v\n", url, valid)
	}
	fmt.Println()

	// IPv4 validation
	fmt.Println("=== IPv4 Address Validation ===")
	ipRe, err := rxp.Compile(ipv4Pattern)
	if err != nil {
		log.Fatal(err)
	}

	ips := []string{
		"192.168.1.1",
		"10.0.0.1",
		"255.255.255.255",
		"256.1.1.1",
		"192.168.1",
	}

	for _, ip := range ips {
		valid := ipRe.Match(ip)
		fmt.Printf("%-20s %v\n", ip, valid)
	}
	fmt.Println()

	// Password strength validation
	fmt.Println("=== Password Strength Validation ===")
	fmt.Println("(Requires: 8+ chars, uppercase, lowercase, digit)")
	passRe, err := rxp.Compile(passwordPattern)
	if err != nil {
		log.Fatal(err)
	}

	passwords := []string{
		"Password123",
		"weakpass",
		"STRONGPASS123",
		"NoDigits",
		"short1A",
	}

	for _, pass := range passwords {
		valid := passRe.Match(pass)
		fmt.Printf("%-20s %v\n", pass, valid)
	}
}
