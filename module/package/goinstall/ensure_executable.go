// https://github.com/SenzdettaCore/blsys

package goinstall

import (
    "fmt"
    "os"
    "path/filepath"
)

func ensureExecutable(remote, osBinPath string) error {
    binName := resolveBinaryName(remote)
    if binName == "" || binName == "." || binName == "/" {
        return nil
    }

    binPath := filepath.Join(osBinPath, binName)
    info, err := os.Stat(binPath)
    if err != nil {
        if os.IsNotExist(err) {
            return nil
        }

        return fmt.Errorf(
            "failed to inspect binary %s (%w)",
            binPath, err,
        )
    }

    if (info.Mode() & 0111) == 0 {
        if err := os.Chmod(binPath, 0755); err != nil {
            return fmt.Errorf(
                "failed to set permission 0755 on %s (%w)",
                binPath, err,
            )
        }
    }

    return nil
}

// Copyright (c) 2026 Senzdetta