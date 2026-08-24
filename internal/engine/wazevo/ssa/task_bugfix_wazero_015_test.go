package ssa

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero015SourceContract(t *testing.T) {
    source, err := os.ReadFile("vs.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return v | Value(typ)<<60") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return v | Value(typ)>>60") {
        t.Fatalf("mutated source contract is still present")
    }
}
