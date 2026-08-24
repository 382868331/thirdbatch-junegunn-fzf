package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf011SourceContract(t *testing.T) {
    source, err := os.ReadFile("tokenizer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if r.begin == rangeEllipsis { // ..N") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if r.begin != rangeEllipsis { // ..N") {
        t.Fatalf("mutated source contract is still present")
    }
}
