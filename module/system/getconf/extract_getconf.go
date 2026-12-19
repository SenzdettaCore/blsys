// https://github.com/SenzdettaCore/blsys

package getconf

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
)

func extractGetconf() (string, string, error) {
    if len(getconfBin) == 0 {
        return "", "", errors.New(
            "embedded getconf binary is empty",
        )
    }

    tmpRoot := os.TempDir()
    cleanupDir := filepath.Join(tmpRoot, getconfDirRelPath)
    targetPath := filepath.Join(tmpRoot, getconfBinRelPath)

    if err := os.MkdirAll(cleanupDir, 0755); err != nil {
        return "", "", fmt.Errorf(
            "failed to create directory %q (%w)",
            cleanupDir, err,
        )
    }

    if err := os.WriteFile(
        targetPath, getconfBin, 0755,
    ); err != nil {
        _ = os.RemoveAll(cleanupDir)
        return "", "", fmt.Errorf(
            "failed to write getconf binary %q (%w)",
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