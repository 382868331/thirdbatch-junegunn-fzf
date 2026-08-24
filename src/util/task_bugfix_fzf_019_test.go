package util

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf019SourceContract(t *testing.T) {
    source, err := os.ReadFile("chars.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "chars.trimLength = AsUint16(i - j + 1)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "chars.trimLength = AsUint16(i - j - 1)") {
        t.Fatalf("mutated source contract is still present")
    }
}
