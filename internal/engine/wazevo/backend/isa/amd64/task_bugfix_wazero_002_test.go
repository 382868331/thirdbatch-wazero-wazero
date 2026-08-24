package amd64

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero002SourceContract(t *testing.T) {
    source, err := os.ReadFile("abi_go_call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if v.RealReg() == execCtrPtr.RealReg() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if v.RealReg() != execCtrPtr.RealReg() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
