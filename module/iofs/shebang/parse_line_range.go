// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "fmt"
    "strconv"
    "strings"
)

func parseLineRange(spec string) (lineRange, error) {
    trimmed := strings.TrimSpace(spec)
    if trimmed == "" {
        return lineRange{}, fmt.Errorf(
            "empty --line value",
        )
    }

    if strings.Contains(trimmed, "-") {
        parts := strings.SplitN(trimmed, "-", 2)
        startStr := strings.TrimSpace(parts[0])
        endStr := strings.TrimSpace(parts[1])

        start, err := strconv.Atoi(startStr)
        if err != nil || start < 1 {
            return lineRange{}, fmt.Errorf(
                "invalid start line %q",
                startStr,
            )
        }

        end, err := strconv.Atoi(endStr)
        if err != nil || end < 1 {
            return lineRange{}, fmt.Errorf(
                "invalid end line %q",
                endStr,
            )
        }

        if start > end {
            return lineRange{}, fmt.Errorf(
                "line start %d cannot be greater than end %d",
                start, end,
            )
        }

        return lineRange{
            enabled: true,
            start: start,
            end: end,
        }, nil
    }

    lineNum, err := strconv.Atoi(trimmed)
    if err != nil || lineNum < 1 {
        return lineRange{}, fmt.Errorf(
            "invalid line number %q",
            trimmed,
        )
    }

    return lineRange{
        enabled: true,
        start: lineNum,
        end: lineNum,
    }, nil
}

// Copyright (c) 2026 Senzdetta