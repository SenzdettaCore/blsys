// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "strings"
)

func isShebangLine(line string) bool {
    return strings.HasPrefix(
        line,
        "#!",
    )
}

// Copyright (c) 2026 Senzdetta