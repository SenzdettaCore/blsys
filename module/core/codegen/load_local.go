// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "os"
)

func loadLocal(filePath string, noExt bool) ([]byte, error) {
    resolvedPath := appendShext(filePath, noExt)
    return os.ReadFile(resolvedPath)
}

// Copyright (c) 2026 Senzdetta