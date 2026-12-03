package main

import "testing"

func TestSample(t *testing.T) {
	lines, err := parse("sample.txt")
	if err != nil {
		t.Fatalf("failed to read sample.txt: %v", err)
	}

	if got := p1(lines); got != 23 {
		t.Errorf("p1(sample) = %d, want 23", got)
	}
	if got := p2(lines); got != 103 {
		t.Errorf("p2(sample) = %d, want 103", got)
	}
}
