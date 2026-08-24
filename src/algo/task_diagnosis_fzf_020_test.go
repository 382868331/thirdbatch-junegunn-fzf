package algo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFzf020SourceContract(t *testing.T) {
    source, err := os.ReadFile("runeindex_x86.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return -1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 0") {
        t.Fatalf("mutated source contract is still present")
    }
}
