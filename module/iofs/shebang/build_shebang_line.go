// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "fmt"
    "strings"
    "os/exec"
)

func buildShebangLine(interp string, useEnv bool) (string, error) {
    cleanInterp := strings.TrimSpace(interp)
    if cleanInterp == "" {
        return "", fmt.Errorf(
            "interpreter cannot be empty",
        )
    }

    if useEnv {
        envPath, err := exec.LookPath("env")
        if err != nil {
            return "", fmt.Errorf(
                "env binary not found in $PATH (%w)",
                err,
            )
        }

        return fmt.Sprintf(
            "#!%s %s",
            envPath, cleanInterp,
        ), nil
    }

    interpPath, err := exec.LookPath(cleanInterp)
    if err != nil {
        return "", fmt.Errorf(
            "interpreter %q not found in $PATH (%w)",
            cleanInterp, err,
        )
    }

    return fmt.Sprintf(
        "#!%s",
        interpPath,
    ), nil
}

// Copyright (c) 2026 Senzdetta