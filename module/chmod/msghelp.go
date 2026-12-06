// https://github.com/SenzdettaCore/blsys

package chmod

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--chmod %s--mode <perm> --target <path>%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sset file, directory, or symlink permissions%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--chmod %s--mode 0644 --target file.txt%s\n" +
            "   %s› %s--chmod %s--mode 0755 --target /usr/bin/something%s\n" +
            "   %s› %s--chmod %s--mode 0000 --target .secdir%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta