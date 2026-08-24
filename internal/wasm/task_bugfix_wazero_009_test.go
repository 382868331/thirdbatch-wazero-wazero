package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero009SourceContract(t *testing.T) {
    source, err := os.ReadFile("func_validation.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "} else if n > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "} else if n >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
