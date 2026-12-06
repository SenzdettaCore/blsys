// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "path/filepath"
)

func appendShext(target string, noExt bool) string {
    if noExt {
        return target
    }

    if filepath.Ext(target) == "" {
        return target + ".sh"
    }

    return target
}

// Copyright (c) 2026 Senzdetta