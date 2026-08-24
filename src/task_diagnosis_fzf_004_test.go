package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFzf004SourceContract(t *testing.T) {
    source, err := os.ReadFile("options.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if loc == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && loc == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
