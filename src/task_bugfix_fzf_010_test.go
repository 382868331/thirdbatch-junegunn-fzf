package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf010SourceContract(t *testing.T) {
    source, err := os.ReadFile("ansi.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s.ul != -1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if s.ul == -1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
