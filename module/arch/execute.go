// https://github.com/SenzdettaCore/blsys

package arch

import (
    "fmt"
    "strings"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var rawMode bool

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--arch":
            case "--raw":
                rawMode = true
            default:
                if strings.HasPrefix(args[i], "-") {
                    invinput.InvalidOption(
                        fmt.Sprintf(
                            "--arch %s",
                            args[i],
                        ),
                    )
                    return
                }
        }
    }

    rawMachine := detectMachine()
    if rawMode {
        fmt.Println(rawMachine)
        return
    }

    kernelBits := detectKernelBits()
    fmt.Println(
        normalizeArch(rawMachine, kernelBits),
    )
}

// Copyright (c) 2026 Senzdetta