package tui

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf009SourceContract(t *testing.T) {
    source, err := os.ReadFile("tcell.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case button&tcell.Button2 != 0:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case button&tcell.Button2 == 0:") {
        t.Fatalf("mutated source contract is still present")
    }
}
