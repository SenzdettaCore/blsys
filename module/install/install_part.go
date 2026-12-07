// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func installPart(part, defaultBackend string) (string, bool) {
    matches := BackendMacroRegex.FindStringSubmatch(part)
    currentBackend := defaultBackend
    pkgTarget := part
    backendAlias := ""

    if len(matches) == 3 {
        backendAlias = strings.TrimSpace(matches[1])
        pkgTarget = strings.TrimSpace(matches[2])

        if registeredCmd, exists := BackendRegistry[
            backendAlias,
        ]; exists {
            currentBackend = registeredCmd
        }
    }

    backendLabel := resolveBackendLabel(
        backendAlias, currentBackend,
    )

    fmt.Printf(
        "%s-> %sTry: %s%s %s(%s%s%s)%s",
        color.DG, color.N, color.GG, pkgTarget,
        color.DG, color.GG, backendLabel, color.DG, color.N,
    )

    exitCode := executeBackend(pkgTarget, currentBackend)
    if exitCode == 0 {
        fmt.Printf(
            " %s- %sexit: %s0%s\n",
            color.DG, color.N, color.GG, color.N,
        )
        return pkgTarget, true
    }

    fmt.Printf(
        " %s- %serror: %s%d%s\n",
        color.DG, color.N, color.R, exitCode, color.N,
    )

    return "", false
}

// Copyright (c) 2026 Senzdetta