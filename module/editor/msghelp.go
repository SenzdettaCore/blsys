// https://github.com/SenzdettaCore/blsys

package editor

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--editor %s<file>%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sopen file in standalone cli editor%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--editor %smyfile.txt%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta