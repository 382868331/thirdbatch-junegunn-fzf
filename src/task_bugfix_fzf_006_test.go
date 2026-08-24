package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf006SourceContract(t *testing.T) {
    source, err := os.ReadFile("merger.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return mg.count < mergerCacheMax") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return mg.count <= mergerCacheMax") {
        t.Fatalf("mutated source contract is still present")
    }
}
