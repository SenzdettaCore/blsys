// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "fmt"
    "os/exec"
)

func checkGitBinary() (string, error) {
    gitPath, err := exec.LookPath("git")
    if err != nil {
        return "", fmt.Errorf(
            "git binary not found in PATH (%w)",
            err,
        )
    }
    return gitPath, nil
}

// Copyright (c) 2026 Senzdetta