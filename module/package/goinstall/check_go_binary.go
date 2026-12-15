// https://github.com/SenzdettaCore/blsys

package goinstall

import (
    "fmt"
    "os/exec"
)

func checkGoBinary() (string, error) {
    goPath, err := exec.LookPath("go")
    if err != nil {
        return "", fmt.Errorf(
            "go binary not found in PATH (%w)",
            err,
        )
    }
    return goPath, nil
}

// Copyright (c) 2026 Senzdetta