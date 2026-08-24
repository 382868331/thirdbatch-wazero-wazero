package wazevo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixWazero005SourceContract(t *testing.T) {
    source, err := os.ReadFile("engine_cache.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, err = io.ReadFull(reader, eightBytes[:4]); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, err = io.ReadFull(reader, eightBytes[:4]); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
