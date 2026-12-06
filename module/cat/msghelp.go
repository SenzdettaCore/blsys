// https://github.com/SenzdettaCore/blsys

package cat

import (
    "fmt"

    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--cat %s<file> [--show <all|nonprinting|zerowidth|tabs|space|end>] [--number]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sdisplay file contents%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--cat %smycode.c%s\n" +
            "   %s› %s--cat %sscript.sh --show tabs --number%s\n" +
            "   %s› %s--cat %snotes.txt --show zerowidth%s\n" +
            "   %s› %s--cat %sfile --show all --number%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta