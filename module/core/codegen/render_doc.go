// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "strings"
)

func renderDoc(raw []byte) []byte {
    src := strings.ReplaceAll(
        string(raw),
        "\r\n", "\n",
    )

    lines := strings.Split(src, "\n")

    var out strings.Builder
    out.Grow(len(src))

    for idx, line := range lines {
        if strings.HasPrefix(
            strings.TrimLeft(
                line, " \t",
            ), "#",
        ) {
            continue
        }

        out.WriteString(expandDocTokens(line))
        if idx < len(lines)-1 {
            out.WriteByte('\n')
        }
    }

    return []byte(out.String())
}

// Copyright (c) 2026 Senzdetta