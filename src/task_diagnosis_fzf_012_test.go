package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFzf012SourceContract(t *testing.T) {
    source, err := os.ReadFile("terminal.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return []int{loc[0], index + pos + 1}") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return []int{loc[1], index + pos + 1}") {
        t.Fatalf("mutated source contract is still present")
    }
}
