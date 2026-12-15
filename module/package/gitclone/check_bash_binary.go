// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "fmt"
    "os/exec"
)

func checkBashBinary() (string, error) {
    bashPath, err := exec.LookPath("bash")
    if err != nil {
        return "", fmt.Errorf(
            "bash binary not found in PATH (%w)",
            err,
        )
    }
    return bashPath, nil
}

// Copyright (c) 2026 Senzdetta