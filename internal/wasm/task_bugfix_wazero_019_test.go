package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero019SourceContract(t *testing.T) {
    source, err := os.ReadFile("store.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, 0, 0, errors.New(\"global index out of range\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 1, 0, 0, errors.New(\"global index out of range\")") {
        t.Fatalf("mutated source contract is still present")
    }
}
