// https://github.com/SenzdettaCore/blsys

package install

import (
    "os"
    "os/exec"
)

func processInstallFile(filePath, binDir string) error {
    _ = binDir

    if err := os.Setenv(
        "__depmode__",
        "install",
    ); err != nil {
        return err
    }

    origBytes, err := os.ReadFile(filePath)
    if err != nil {
        return err
    }

    origStr := string(origBytes)
    newContent := injectInstallRuntime(origStr)

    if origStr != newContent {
        if err := os.WriteFile(
            filePath,
            []byte(newContent),
            0755,
        ); err != nil {
            return err
        }
    } else {
        if err := os.Chmod(filePath, 0755); err != nil {
            return err
        }
    }

    cmd := exec.Command("bash", filePath)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Env = append(
        os.Environ(),
        "__depmode__=install",
    )

    if err := cmd.Run(); err != nil {
        if exitErr, ok := err.(*exec.ExitError); ok {
            os.Exit(exitErr.ExitCode())
        }
        return err
    }

    return nil
}

// Copyright (c) 2026 Senzdetta