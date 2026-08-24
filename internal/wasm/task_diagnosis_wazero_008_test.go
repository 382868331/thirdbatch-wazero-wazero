package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisWazero008SourceContract(t *testing.T) {
    source, err := os.ReadFile("counts.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if m.NameSection != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if m.NameSection == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
