package algo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf017SourceContract(t *testing.T) {
    source, err := os.ReadFile("runeindex_ref.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return -1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return + 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
