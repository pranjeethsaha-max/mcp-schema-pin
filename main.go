package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "io"
    "os"
    "sort"
    "strings"
)

const exitOK = 0
const exitDrift = 1
const exitError = 2

func main() {
    os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
    if len(args) == 0 {
        printUsage(stderr)
        return exitError
    }

    sub := args[0]
    fs := flag.NewFlagSet(sub, flag.ContinueOnError)
    fs.SetOutput(stderr)

    switch sub {
    case "hash":
        raw := fs.Bool("raw", false, "hash raw bytes instead of canonical JSON")
        if err := fs.Parse(args[1:]); err != nil {
            return exitError
        }
        if fs.NArg() != 1 {
            printUsage(stderr)
            return exitError
        }
        sum, err := hashFile(fs.Arg(0), *raw)
        if err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        fmt.Fprintln(stdout, sum)
        return exitOK

    case "pin":
        lockPath := fs.String("lock", "schemas.lock.json", "path to lockfile")
        name := fs.String("name", "", "schema entry name (defaults to file path)")
        raw := fs.Bool("raw", false, "hash raw bytes instead of canonical JSON")
        if err := fs.Parse(args[1:]); err != nil {
            return exitError
        }
        if fs.NArg() != 1 {
            printUsage(stderr)
            return exitError
        }
        filePath := fs.Arg(0)
        entryName := *name
        if entryName == "" {
            entryName = filePath
        }
        sum, err := hashFile(filePath, *raw)
        if err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        lock, err := loadLock(*lockPath)
        if err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        lock.Schemas[entryName] = sum
        if err := saveLock(*lockPath, lock); err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        fmt.Fprintf(stdout, "PINNED %s -> %s\n", entryName, sum)
        return exitOK

    case "verify":
        lockPath := fs.String("lock", "schemas.lock.json", "path to lockfile")
        name := fs.String("name", "", "schema entry name (defaults to file path)")
        raw := fs.Bool("raw", false, "hash raw bytes instead of canonical JSON")
        if err := fs.Parse(args[1:]); err != nil {
            return exitError
        }
        if fs.NArg() != 1 {
            printUsage(stderr)
            return exitError
        }
        filePath := fs.Arg(0)
        entryName := *name
        if entryName == "" {
            entryName = filePath
        }
        lock, err := loadLock(*lockPath)
        if err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        expected, ok := lock.Schemas[entryName]
        if !ok {
            fmt.Fprintf(stderr, "DRIFT %s: missing from %s\n", entryName, *lockPath)
            return exitDrift
        }
        actual, err := hashFile(filePath, *raw)
        if err != nil {
            fmt.Fprintf(stderr, "error: %v\n", err)
            return exitError
        }
        if !strings.EqualFold(expected, actual) {
            fmt.Fprintf(stderr, "DRIFT %s: expected %s, got %s\n", entryName, expected, actual)
            return exitDrift
        }
        fmt.Fprintf(stdout, "PASS %s (%s)\n", entryName, actual)
        return exitOK

    case "help", "-h", "--help":
        printUsage(stdout)
        return exitOK

    default:
        printUsage(stderr)
        return exitError
    }
}

func printUsage(w io.Writer) {
    fmt.Fprintln(w, `mcp-schema-pin - deterministic SHA-256 lockfile checker for MCP/tool JSON schemas

Usage:
  mcp-schema-pin hash [--raw] <schema.json>
  mcp-schema-pin pin [--lock schemas.lock.json] [--name id] [--raw] <schema.json>
  mcp-schema-pin verify [--lock schemas.lock.json] [--name id] [--raw] <schema.json>`)
}

type lockFile struct {
    Version int               `json:"version"`
    Schemas map[string]string `json:"schemas"`
}

func loadLock(path string) (lockFile, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        if errors.Is(err, os.ErrNotExist) {
            return lockFile{Version: 1, Schemas: map[string]string{}}, nil
        }
        return lockFile{}, err
    }
    var lf lockFile
    if err := json.Unmarshal(data, &lf); err != nil {
        return lockFile{}, err
    }
    if lf.Schemas == nil {
        lf.Schemas = map[string]string{}
    }
    if lf.Version == 0 {
        lf.Version = 1
    }
    return lf, nil
}

func saveLock(path string, lf lockFile) error {
    keys := make([]string, 0, len(lf.Schemas))
    for k := range lf.Schemas {
        keys = append(keys, k)
    }
    sort.Strings(keys)

    ordered := make(map[string]string, len(keys))
    for _, k := range keys {
        ordered[k] = lf.Schemas[k]
    }
    lf.Schemas = ordered

    out, err := json.MarshalIndent(lf, "", "  ")
    if err != nil {
        return err
    }
    out = append(out, '\n')
    return os.WriteFile(path, out, 0o600)
}

func hashFile(path string, raw bool) (string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return "", err
    }
    if raw {
        sum := sha256.Sum256(data)
        return hex.EncodeToString(sum[:]), nil
    }
    var decoded any
    if err := json.Unmarshal(data, &decoded); err != nil {
        return "", fmt.Errorf("invalid JSON in %s: %w", path, err)
    }
    canonical, err := json.Marshal(decoded)
    if err != nil {
        return "", err
    }
    sum := sha256.Sum256(canonical)
    return hex.EncodeToString(sum[:]), nil
}