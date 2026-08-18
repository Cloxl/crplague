package config

import "testing"

func TestFilter(t *testing.T) {
	f := NewFilter("txt,.MD")
	if !f.Allows("x.txt") || !f.Allows("X.MD") || f.Allows("x.png") {
		t.Fatal("filter mismatch")
	}
}
