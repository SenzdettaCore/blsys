// https://github.com/SenzdettaCore/blsys

package runcmd

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--runcmd %s<cmds...> [--print <message>] [--no-suppress]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %srun a subprocess and print a message%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--runcmd %s'whoami'%s\n" +
            "   %s› %s--runcmd %s'num=1; echo $num; num=2; echo $num' --print 'test' --no-suppress%s\n" +
            "   %s› %s--runcmd %s'gcc mytool.c -o mytool' --print 'compiling mytool...'%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta