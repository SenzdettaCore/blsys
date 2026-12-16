// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func processShebangFile(
    filePath string,
    opts shebangOptions, newShebang string,
) error {
    info, err := os.Stat(filePath)
    if err != nil {
        return err
    }

    rawBytes, err := os.ReadFile(filePath)
    if err != nil {
        return err
    }

    rawStr := string(rawBytes)
    hasCRLF := strings.Contains(rawStr, "\r\n")
    normalized := strings.ReplaceAll(rawStr, "\r\n", "\n")

    lines := strings.Split(normalized, "\n")
    var outLines []string
    var matches []shebangMatch
    modified := false

    for idx, line := range lines {
        lineNum := idx + 1
        if isShebangLine(line) && opts.lines.contains(lineNum) {
            matches = append(
                matches, shebangMatch{
                    filePath: filePath,
                    lineNum: lineNum,
                    content: line,
                },
            )

            if opts.remove {
                modified = true
                continue
            }

            if opts.setInterp != "" {
                modified = true
                outLines = append(outLines, newShebang)
                continue
            }
        }

        outLines = append(outLines, line)
    }

    if opts.setInterp == "" && !opts.remove {
        for _, m := range matches {
            fmt.Printf(
                "%s%s %s(%s%d%s)%s: %s%s%s\n",
                color.GG, m.filePath,
                color.DG, color.CC, m.lineNum, color.DG, color.N,
                color.GG, m.content, color.N,
            )
        }
        return nil
    }

    if !modified {
        return nil
    }

    joined := strings.Join(outLines, "\n")
    if hasCRLF {
        joined = strings.ReplaceAll(joined, "\n", "\r\n")
    }

    perm := info.Mode().Perm()
    if perm == 0 {
        perm = 0755
    }

    if err := os.WriteFile(
        filePath,
        []byte(joined),
        perm,
    ); err != nil {
        return err
    }

    for _, m := range matches {
        if opts.remove {
            fmt.Printf(
                "%s[*] %sRemoved shebang: %s%s %s(%s%d%s)%s: %s%s%s\n",
                color.B, color.N, color.GG, m.filePath,
                color.DG, color.CC, m.lineNum, color.DG, color.N,
                color.GG, m.content, color.N,
            )
        } else {
            fmt.Printf(
                "%s[+] %sUpdated shebang: %s%s %s(%s%d%s) -> %s%s%s\n",
                color.GG, color.N, color.GG, m.filePath,
                color.DG, color.CC, m.lineNum, color.DG,
                color.GG, newShebang, color.N,
            )
        }
    }

    return nil
}

// Copyright (c) 2026 Senzdetta