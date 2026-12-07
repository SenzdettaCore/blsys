// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    useOSRelease := false

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--osrelease":
                useOSRelease = true
            default:
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--libtype %s",
                        args[i],
                    ),
                )
                os.Exit(1)
        }
    }

    var out string
    if useOSRelease {
        out = dWithOSRel(
            "/etc/os-release",
        )
    } else {
        out = detectNative()
    }

    fmt.Print(
        strings.ToLower(
            strings.TrimSpace(out),
        ),
    )
}

// Copyright (c) 2026 Senzdetta