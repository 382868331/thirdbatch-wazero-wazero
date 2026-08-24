package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisWazero020SourceContract(t *testing.T) {
    source, err := os.ReadFile("memory.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, false") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 1, false") {
        t.Fatalf("mutated source contract is still present")
    }
}
