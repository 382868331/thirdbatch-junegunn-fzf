package algo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf005SourceContract(t *testing.T) {
    source, err := os.ReadFile("algo.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i > 0 && j >= int(F[i]) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i >= 0 && j >= int(F[i]) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
