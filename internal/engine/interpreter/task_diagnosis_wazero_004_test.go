package interpreter

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisWazero004SourceContract(t *testing.T) {
    source, err := os.ReadFile("interpreter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if op.B2 == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if op.B2 != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
