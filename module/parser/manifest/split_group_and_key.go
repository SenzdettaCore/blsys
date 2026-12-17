// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "strings"
)

func splitGroupAndKey(target string) (
    groupName, keyName string,
) {
    if dotIdx := strings.Index(
        target, ".",
    ); dotIdx != -1 {
        return strings.TrimSpace(
            target[:dotIdx],
        ), strings.TrimSpace(
            target[dotIdx+1:],
        )
    }

    return "", strings.TrimSpace(target)
}

// Copyright (c) 2026 Senzdetta