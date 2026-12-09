package main

import "testing"

func TestSample(t *testing.T) {
	lines, err := parse("sample.txt")
	if err != nil {
		t.Fatalf("failed to read sample.txt: %v", err)
	}

	if got, want := p1(lines), "dceacbed"; got != want {
		t.Errorf("p1(sample) = %q, want %q", got, want)
	}
	if got, want := p2(lines), "edebcaac"; got != want {
		t.Errorf("p2(sample) = %q, want %q", got, want)
	}
}
