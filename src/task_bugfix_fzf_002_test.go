package fzf

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf002SourceContract(t *testing.T) {
    source, err := os.ReadFile("core.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "headerUpdated = total >= int(headerLines)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "headerUpdated = total > int(headerLines)") {
        t.Fatalf("mutated source contract is still present")
    }
}
