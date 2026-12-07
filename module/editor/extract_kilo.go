// https://github.com/SenzdettaCore/blsys

package editor

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
)

func extractKilo() (string, string, error) {
    if len(kiloBin) == 0 {
        return "", "", errors.New(
            "embedded kilo binary is empty",
        )
    }

    tmpRoot := os.TempDir()
    cleanupDir := filepath.Join(tmpRoot, kiloDirRelPath)
    targetPath := filepath.Join(tmpRoot, kiloBinRelPath)

    if err := os.MkdirAll(cleanupDir, 0755); err != nil {
        return "", "", fmt.Errorf(
            "failed to create directory %q (%w)",
            cleanupDir, err,
        )
    }

    if err := os.WriteFile(
        targetPath, kiloBin, 0755,
    ); err != nil {
        _ = os.RemoveAll(cleanupDir)
        return "", "", fmt.Errorf(
            "failed to write kilo binary %q (%w)",
            targetPath, err,
        )
    }

    if err := os.Chmod(targetPath, 0755); err != nil {
        _ = os.RemoveAll(cleanupDir)
        return "", "", fmt.Errorf(
            "failed to set permissions on %q (%w)",
            targetPath, err,
        )
    }

    return targetPath, cleanupDir, nil
}

// Copyright (c) 2026 Senzdetta