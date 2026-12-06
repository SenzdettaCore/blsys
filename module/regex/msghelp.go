// https://github.com/SenzdettaCore/blsys

package regex

import (
    "fmt"

    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--regex %s<pattern> [--string <target>|--stdin]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %smatch regular expressions against a string or standard input%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        ex1 := "'[0-9]+' --string 'order-42-item-9'"
        ex2 := "'v[0-9]+\\.[0-9]+\\.[0-9]+' --string 'release v1.12.0 built from main'"
        ex3 := "'\\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\b' --stdin"
        ex4 := "'(?m)^\\[(?:ERROR|CRIT|FATAL)\\]\\s+.*(?:timeout|refused|oom).*' --stdin"

        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--regex %s%s%s\n" +
            "   %s› %s--regex %s%s%s\n" +
            "   %s› %s--regex %s%s%s\n" +
            "   %s› %s--regex %s%s%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, ex1, color.N,
            color.DG, color.GG, color.CC, ex2, color.N,
            color.DG, color.GG, color.CC, ex3, color.N,
            color.DG, color.GG, color.CC, ex4, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta