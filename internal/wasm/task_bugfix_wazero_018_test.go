package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero018SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 1; i < len(newRegion); i *= 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 1; i <= len(newRegion); i *= 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
