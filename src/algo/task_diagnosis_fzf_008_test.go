package algo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFzf008SourceContract(t *testing.T) {
    source, err := os.ReadFile("runeindex_ref.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if runes[i] == lower || runes[i] == upper {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if runes[i] == lower && runes[i] == upper {") {
        t.Fatalf("mutated source contract is still present")
    }
}
