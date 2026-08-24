package arm64

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero014SourceContract(t *testing.T) {
    source, err := os.ReadFile("lower_mem.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case a64sExist && offsetFitsInAddressModeKindRegUnsignedImm12(size, offset):") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case a64sExist || offsetFitsInAddressModeKindRegUnsignedImm12(size, offset):") {
        t.Fatalf("mutated source contract is still present")
    }
}
