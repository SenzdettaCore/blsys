// https://github.com/SenzdettaCore/blsys

package head

import (
    "fmt"
    "strings"
    "strconv"
)

func parseSliceSpec(raw string) (sliceSpec, error) {
    s := strings.TrimSpace(raw)
    if s == "" {
        return sliceSpec{}, fmt.Errorf(
            "empty value",
        )
    }

    if dashIdx := strings.IndexByte(s[1:], '-'); dashIdx != -1 {
        idx := dashIdx + 1
        start, err1 := strconv.Atoi(
            strings.TrimSpace(s[:idx]),
        )

        end, err2 := strconv.Atoi(
            strings.TrimSpace(s[idx+1:]),
        )

        if (err1 != nil ||
            err2 != nil ||
            start < 1 ||
            end < start) {
                return sliceSpec{}, fmt.Errorf(
                    "invalid range %q",
                    raw,
                )
        }

        return sliceSpec{
            enabled: true,
            hasRange: true,
            start: start,
            end: end,
        }, nil
    }

    if strings.HasPrefix(s, "-") {
        n, err := strconv.Atoi(
            strings.TrimSpace(s[1:]),
        )

        if err != nil || n < 0 {
            return sliceSpec{}, fmt.Errorf(
                "invalid negative count %q",
                raw,
            )
        }

        return sliceSpec{
            enabled: true,
            fromEnd: true,
            count: n,
        }, nil
    }

    n, err := strconv.Atoi(s)
    if err != nil || n < 0 {
        return sliceSpec{}, fmt.Errorf(
            "invalid count %q",
            raw,
        )
    }

    return sliceSpec{
        enabled: true,
        count: n,
    }, nil
}

// Copyright (c) 2026 Senzdetta