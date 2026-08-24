package spectest

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisWazero012SourceContract(t *testing.T) {
    source, err := os.ReadFile("spectest.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "matched = matched &&") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "matched = matched ||") {
        t.Fatalf("mutated source contract is still present")
    }
}
