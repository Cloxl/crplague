package transform

import "testing"

func TestLFToCRLF(t *testing.T) {
	tests := []struct {
		in    string
		keep  bool
		want  string
		added int
	}{
		{"a\nb\n", false, "a\r\nb\r\n", 2},
		{"a\r\nb\n", false, "a\r\nb\r\n", 1},
		{"#!/bin/sh\necho x\n", true, "#!/bin/sh\necho x\r\n", 1},
		{"no newline", true, "no newline", 0},
	}
	for _, tt := range tests {
		got, n := LFToCRLF([]byte(tt.in), tt.keep)
		if string(got) != tt.want || n != tt.added {
			t.Fatalf("got %q/%d, want %q/%d", got, n, tt.want, tt.added)
		}
	}
}
