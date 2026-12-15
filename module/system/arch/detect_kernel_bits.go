// https://github.com/SenzdettaCore/blsys

package arch

import (
    "strconv"
)

func detectKernelBits() string {
    if strconv.IntSize == 32 || strconv.IntSize == 64 {
        return strconv.Itoa(strconv.IntSize)
    }
    return ""
}

// Copyright (c) 2026 Senzdetta