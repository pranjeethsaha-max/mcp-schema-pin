package main

import (
    "bytes"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func writeFile(t *testing.T, path, content string) {
    t.Helper()
    if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
        t.Fatalf("writeFile(%s): %v", path, err)
    }
}

func TestCanonicalPinAndVerify(t *testing.T) {
    tmp := t.TempDir()
    schemaA := filepath.Join(tmp, "tool.json")
    schemaB := filepath.Join(tmp, "tool_reformatted.json")
    lockPath := filepath.Join(tmp, "schemas.lock.json")

    writeFile(t, schemaA, `{"name":"transfer","version":1,"params":{"amount":"number"}}`)
    writeFile(t, schemaB, "{\n  \"params\": {\"amount\": \"number\"},\n  \"version\": 1,\n  \"name\": \"transfer\"\n}\n")

    var out, errBuf bytes.Buffer
    if code := run([]string{"pin", "--lock", lockPath, "--name", "transfer", schemaA}, &out, &errBuf); code != exitOK {
        t.Fatalf("pin failed: code=%d stderr=%s", code, errBuf.String())
    }

    out.Reset()
    errBuf.Reset()
    if code := run([]string{"verify", "--lock", lockPath, "--name", "transfer", schemaB}, &out, &errBuf); code != exitOK {
        t.Fatalf("verify on canonical-equivalent JSON failed: code=%d stdout=%s stderr=%s", code, out.String(), errBuf.String())
    }
    if !strings.Contains(out.String(), "PASS transfer") {
        t.Fatalf("unexpected stdout: %s", out.String())
    }

    writeFile(t, schemaB, `{"name":"transfer","version":2,"params":{"amount":"number"}}`)
    out.Reset()
    errBuf.Reset()
    if code := run([]string{"verify", "--lock", lockPath, "--name", "transfer", schemaB}, &out, &errBuf); code != exitDrift {
        t.Fatalf("expected DRIFT exit code %d, got %d (stdout=%s stderr=%s)", exitDrift, code, out.String(), errBuf.String())
    }
}

func TestMissingLockEntryReturnsDrift(t *testing.T) {
    tmp := t.TempDir()
    schema := filepath.Join(tmp, "tool.json")
    lockPath := filepath.Join(tmp, "schemas.lock.json")
    writeFile(t, schema, `{"name":"read_only"}`)

    var out, errBuf bytes.Buffer
    code := run([]string{"verify", "--lock", lockPath, schema}, &out, &errBuf)
    if code != exitDrift {
        t.Fatalf("expected exitDrift (%d), got %d", exitDrift, code)
    }
}