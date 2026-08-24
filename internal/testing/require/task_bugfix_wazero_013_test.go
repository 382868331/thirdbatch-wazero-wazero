package require

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero013SourceContract(t *testing.T) {
    source, err := os.ReadFile("require.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "builder.WriteString(fmt.Sprintf(\"%s: %v\", m1, formatWithArgs[0]))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "builder.WriteString(fmt.Sprintf(\"%s: %v\", m1, formatWithArgs[1]))") {
        t.Fatalf("mutated source contract is still present")
    }
}
