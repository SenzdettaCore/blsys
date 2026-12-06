// https://github.com/SenzdettaCore/blsys

package create

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--create %s--type <dir|file> --target <path> [--mode <perm>] [--force]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %screate a new file or directory with permission%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--create %s--type file --target myfile.txt%s\n" +
            "   %s› %s--create %s--create file --target myfile.txt --mode 0644%s\n" +
            "   %s› %s--create %s--create dir --target mydir --mode 0755 --force%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta