// https://github.com/SenzdettaCore/blsys

package remove

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--remove %s<target>%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sdelete files, directories, or symlinks%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--remove %smyfile.txt%s\n" +
            "   %s› %s--remove %smydir%s\n" +
            "   %s› %s--remove %smysymlink%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta