package main

import (
	"testing"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"0", "ศูนย์"},
		{"1", "หนึ่ง"},
		{"10", "สิบ"},
		{"11", "สิบเอ็ด"},
		{"20", "ยี่สิบ"},
		{"21", "ยี่สิบเอ็ด"},
		{"100", "หนึ่งร้อย"},
		{"101", "หนึ่งร้อยเอ็ด"},
		{"1000", "หนึ่งพัน"},
		{"1001", "หนึ่งพันเอ็ด"},
		{"1000000", "หนึ่งล้าน"},
		{"1000001", "หนึ่งล้านเอ็ด"},
		{"11000000", "สิบเอ็ดล้าน"},
		{"1000000000", "หนึ่งพันล้าน"},
		{"1000000001", "หนึ่งพันล้านเอ็ด"},
		{"10000001", "สิบล้านเอ็ด"},
		{"1000000000000", "หนึ่งล้านล้าน"},
		{"1000000000001", "หนึ่งล้านล้านเอ็ด"},
	}

	for _, tc := range tests {
		res, err := Convert(tc.input)
		if err != nil {
			t.Errorf("Unexpected error for input %s: %v", tc.input, err)
			continue
		}
		if res != tc.expected {
			t.Errorf("Input %s: expected %s, got %s", tc.input, tc.expected, res)
		}
	}
}

func TestConvertInvalid(t *testing.T) {
	invalids := []string{
		"abc",
		"12a",
		"1.2.3",
		"--1",
		"",
		" ",
		"1..2",
		"one",
		"-10",
		"1.5",
	}

	for _, input := range invalids {
		res, err := Convert(input)
		if err == nil {
			t.Errorf("Expected error for input '%s', got result '%s'", input, res)
		}
	}
}
