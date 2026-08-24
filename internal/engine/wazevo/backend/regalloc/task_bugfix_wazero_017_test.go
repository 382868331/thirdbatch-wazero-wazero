package regalloc

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero017SourceContract(t *testing.T) {
    source, err := os.ReadFile("regalloc.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if last := using.lastUse; r == RealRegInvalid || isPreferred || last == -1 || (lastUseAt != -1 && last > lastUseAt) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if last := using.lastUse; r == RealRegInvalid || isPreferred || last == -1 || (lastUseAt != -1 || last > lastUseAt) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
