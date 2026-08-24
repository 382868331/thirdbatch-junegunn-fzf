package tui

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFzf003SourceContract(t *testing.T) {
    source, err := os.ReadFile("light.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return Event{EventType(r.buffer[0]), 0, nil}") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return Event{EventType(r.buffer[1]), 0, nil}") {
        t.Fatalf("mutated source contract is still present")
    }
}
