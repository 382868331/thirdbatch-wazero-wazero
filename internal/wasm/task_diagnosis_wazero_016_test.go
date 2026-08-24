package wasm

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisWazero016SourceContract(t *testing.T) {
    source, err := os.ReadFile("store.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if expected.Mutable && expected.ValType != importedGlobal.Type.ValType ||") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if expected.Mutable || expected.ValType != importedGlobal.Type.ValType ||") {
        t.Fatalf("mutated source contract is still present")
    }
}
