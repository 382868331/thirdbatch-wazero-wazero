package arm64

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero011SourceContract(t *testing.T) {
    source, err := os.ReadFile("instr_encoding.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if l := len(m.compiler.Buf()); l > maxFunctionExecutableSize {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if l := len(m.compiler.Buf()); l >= maxFunctionExecutableSize {") {
        t.Fatalf("mutated source contract is still present")
    }
}
