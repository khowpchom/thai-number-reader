package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	digitWords = []string{"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}
	positions  = []string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน", "ล้าน"}
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run thai_number.go <number>")
		return
	}

	input := os.Args[1]
	result, err := Convert(input)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(result)
}

// Convert takes a string input (number) and returns the Thai reading.
func Convert(input string) (string, error) {
	// Validate input format
	if !isValidNumber(input) {
		return "", errors.New("ค่าที่ระบุไม่ใช่ตัวเลขจำนวนเต็มบวกที่ถูกต้อง (Input must be a valid positive integer)")
	}

	// Read integer part
	thaiText := readIntegerString(input)

	return thaiText, nil
}

// isValidNumber checks if the string is a valid positive integer
func isValidNumber(s string) bool {
	// Regex for digits only
	re := regexp.MustCompile(`^\d+$`)
	return re.MatchString(s)
}

// readIntegerString converts a string of digits to Thai text.
// It handles large numbers by splitting into groups of millions.
func readIntegerString(s string) string {
	// Remove leading zeros
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "ศูนย์"
	}

	// Process in groups of 6 digits (from right to left)
	chunks := []string{}
	for len(s) > 0 {
		end := len(s)
		start := max(end-6, 0)
		chunks = append(chunks, s[start:end])
		s = s[:start]
	}

	// Process chunks
	var result strings.Builder
	for i := len(chunks) - 1; i >= 0; i-- {
		chunkVal := chunks[i]
		chunkText := readBelowMillion(chunkVal)

		if chunkText != "" {
			result.WriteString(chunkText)

			// Add "Lan" for each chunk except the last one (index 0)
			for k := 0; k < i; k++ {
				result.WriteString("ล้าน")
			}
		}
	}

	return result.String()
}

// readBelowMillion handles numbers < 1,000,000 (up to 6 digits)
func readBelowMillion(s string) string {
	length := len(s)
	if length == 0 {
		return ""
	}

	var sb strings.Builder
	for i, char := range s {
		digit := int(char - '0')
		position := length - 1 - i // 0 for Unit, 1 for Tens, etc.

		if digit == 0 {
			continue
		}

		valWord := digitWords[digit]

		// Rules for positions
		switch position {
		case 1: // Tens (Sib)
			switch digit {
			case 2:
				valWord = "ยี่"
			case 1:
				valWord = "" // Don't say "Neung" for 10
			}
		case 0: // Units
			if digit == 1 && length > 1 {
				valWord = "เอ็ด"
			}
		}

		sb.WriteString(valWord)
		sb.WriteString(positions[position])
	}

	res := sb.String()
	// Fix the "Et" logic for single "1" in a chunk (if it was "000001")
	// If the loop produced "เอ็ด", it means it saw length > 1.
	// But if the input was "1" (length 1), it produced "หนึ่ง".
	// The caller (readIntegerString) passes unpadded chunks?
	// No, readIntegerString passes `s[start:end]`.
	// `s` was trimmed of leading zeros GLOBALLY.
	// But chunks are just substrings.
	// So "1,000,001" -> Chunks ["000001", "1"].
	// Chunk 0 is "000001". Length 6.
	// So readBelowMillion sees "000001".
	// Loop runs. Last digit 1. position 0. length 6 > 1.
	// Produces "เอ็ด". Correct.

	return res
}
