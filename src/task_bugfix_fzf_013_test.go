package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf013SourceContract(t *testing.T) {
    source, err := os.ReadFile("pattern.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "startIdx = int(p.startIndex - chunk.items[0].Index())") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "startIdx = int(p.startIndex - chunk.items[1].Index())") {
        t.Fatalf("mutated source contract is still present")
    }
}
