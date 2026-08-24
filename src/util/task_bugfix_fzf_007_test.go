package util

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf007SourceContract(t *testing.T) {
    source, err := os.ReadFile("chars.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if runes := chars.optionalRunes(); runes != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if runes := chars.optionalRunes(); runes == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
