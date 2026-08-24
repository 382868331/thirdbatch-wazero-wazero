package binary

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero001SourceContract(t *testing.T) {
    source, err := os.ReadFile("const_expr.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := enabledFeatures.RequireEnabled(api.CoreFeatureBulkMemoryOperations); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := enabledFeatures.RequireEnabled(api.CoreFeatureBulkMemoryOperations); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
