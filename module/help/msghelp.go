// https://github.com/SenzdettaCore/blsys

package help

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--help %s[--example] [--showinfo]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sshow help menu and usage example\n",
            color.DG, sym, color.WW,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--help%s\n" +
            "   %s› %s--help %s--example%s\n" +
            "   %s› %s--help %s--showinfo --example%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta