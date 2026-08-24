package tui

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf014SourceContract(t *testing.T) {
    source, err := os.ReadFile("light_unix.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if paste != nil && paste[1][0] != '0' {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if paste != nil || paste[1][0] != '0' {") {
        t.Fatalf("mutated source contract is still present")
    }
}
