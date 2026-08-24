package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf015SourceContract(t *testing.T) {
    source, err := os.ReadFile("ansi.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "state256++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "state256--") {
        t.Fatalf("mutated source contract is still present")
    }
}
