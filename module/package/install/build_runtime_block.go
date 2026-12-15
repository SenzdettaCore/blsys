// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func buildRuntimeBlock() string {
    return installRuntimeStart +
        "\n" +
        strings.Trim(
            installRuntimeBody,
            "\r\n",
        ) + "\n" +
        installRuntimeEnd
}

// Copyright (c) 2026 Senzdetta