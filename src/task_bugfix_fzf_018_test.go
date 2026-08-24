package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf018SourceContract(t *testing.T) {
    source, err := os.ReadFile("result.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if a[1] > b[1] {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if a[0] > b[1] {") {
        t.Fatalf("mutated source contract is still present")
    }
}
