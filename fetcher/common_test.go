package main

import "testing"

func TestCleanString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "title with punctuation and Unicode",
			input: "Jürgen: What's New in Go 1.24? 東京",
			want:  "Jürgen: What's New in Go 1.24? 東京",
		},
		{
			name:  "description with punctuation and Unicode",
			input: "  Café 東京: learn <T> & Rust.\nWhat’s next?  ",
			want:  "Café 東京: learn <T> & Rust. What’s next?",
		},
		{
			name:  "title punctuation",
			input: `Release 2.1: What's "new"?`,
			want:  `Release 2.1: What's "new"?`,
		},
		{
			name:  "description symbols",
			input: "Try C++, R&D, and <tags>!",
			want:  "Try C++, R&D, and <tags>!",
		},
		{
			name:  "combining accents, emoji and XML punctuation",
			input: "Cafe\u0301 — 👩‍💻 <Go> & Rust!",
			want:  "Cafe\u0301 — 👩‍💻 <Go> & Rust!",
		},
		{
			name:  "trim and collapse whitespace",
			input: " \tHello,\r\n\u00a0\u2003世界!\v\f Go  ",
			want:  "Hello, 世界! Go",
		},
		{
			name:  "whitespace only",
			input: "\t \n\u2003",
			want:  "",
		},
		{
			name:  "remove XML-invalid characters",
			input: "a\x00b\x1fc\ufffed\uffffe",
			want:  "abcde",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanString(tt.input); got != tt.want {
				t.Errorf("cleanString(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}
