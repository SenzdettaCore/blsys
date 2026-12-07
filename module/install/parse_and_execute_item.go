// https://github.com/SenzdettaCore/blsys

package install

import (
    "fmt"
    "strings"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func parseAndExecuteItem(
    rawInput, defaultBackend, binDir string,
) int {
    rawInput = strings.TrimSpace(rawInput)
    if rawInput == "" {
        return 1
    }

    targetAlias := ""
    input := rawInput

    if strings.Contains(rawInput, "->") {
        parts := strings.SplitN(rawInput, "->", 2)
        input = strings.TrimSpace(parts[0])

        targetAlias = strings.ReplaceAll(parts[1], " ", "")
        targetAlias = strings.ReplaceAll(targetAlias, "\t", "")
    }

    processedPkg := ""
    if strings.Contains(input, "::") {
        parts := strings.Split(input, "::")
        allowSkip := false

        for _, part := range parts {
            part = strings.TrimSpace(part)
            if part == "" {
                continue
            }

            if part == "-" {
                allowSkip = true
                continue
            }

            if pkg, ok := installPart(part, defaultBackend); ok {
                processedPkg = pkg
                break
            }
        }

        if processedPkg == "" && allowSkip {
            fmt.Printf(
                "%s-> %sSkipped...\n",
                color.DG, color.N,
            )
            return 0
        }
    } else {
        if pkg, ok := installPart(input, defaultBackend); ok {
            processedPkg = pkg
        }
    }

    if processedPkg != "" && targetAlias != "" {
        targetPath := filepath.Join(
            binDir, targetAlias,
        )

        errCode := createSymlink(
            processedPkg, targetAlias, binDir,
        )

        if errCode == 0 {
            fmt.Printf(
                "%s-> %sSymlink: %s%s %s-> %s%s%s\n",
                color.DG, color.N, color.GG, targetAlias,
                color.DG, color.GG, targetPath, color.N,
            )
        }

        return errCode
    } else if processedPkg == "" {
        return 1
    }

    return 0
}

// Copyright (c) 2026 Senzdetta