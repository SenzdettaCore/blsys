// https://github.com/SenzdettaCore/blsys

package version

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Execute(args []string) {
    const __version__ = "v0.1.20261217"
    fmt.Printf(
        "%s%s\n",
        color.N, __version__,
    )
}

// Copyright (c) 2026 Senzdetta