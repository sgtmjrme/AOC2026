package main

import "testing"

func TestSample(t *testing.T) {
	lines, err := parse("sample.txt")
	if err != nil {
		t.Fatalf("failed to read sample.txt: %v", err)
	}

	if got := p1(lines); got != 91 {
		t.Errorf("p1(sample) = %d, want 91", got)
	}
	if got := p2(lines); got != 196 {
		t.Errorf("p2(sample) = %d, want 196", got)
	}
}
