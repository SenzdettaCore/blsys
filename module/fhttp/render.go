// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "strings"
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func (pw *progressWriter) render() {
    if pw.total > 0 {
        pct := float64(pw.downloaded) / float64(pw.total) * 100
        if pct > 100 {
            pct = 100
        }

        width := 24

        filled := int(pct / 100 * float64(width))
        if filled > width {
            filled = width
        }

        bar := strings.Repeat(
            "=",
            filled,
        ) + strings.Repeat(" ", width-filled)

        fmt.Printf(
            "\r%s[*] %sProcess: %s[%s%s%s] %s%5.1f%% %s(%s%s %s/ %s%s%s)%s\x1b[K",
            color.B, color.N, color.DG, color.BB, bar, color.DG,
            color.GG, pct,
            color.DG, color.CC, humanBytes(pw.downloaded),
            color.DG, color.CC, humanBytes(pw.total), color.DG,
            color.N,
        )
    } else {
        ch := spinnerChars[pw.spinIdx%len(spinnerChars)]
        pw.spinIdx++
        fmt.Printf(
            "\r%s[%s%c%s] %sDownloaded: %s%s%s\x1b[K",
            color.DG, color.GG, ch, color.DG, color.N,
            color.CC, humanBytes(pw.downloaded), color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta