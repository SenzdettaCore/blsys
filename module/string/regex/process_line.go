// https://github.com/SenzdettaCore/blsys

package regex

import (
    "fmt"
    "regexp"
)

func processLine(
    re *regexp.Regexp,
    target string,
    hasReplace bool,
    replacement string,
) {
    if hasReplace {
        fmt.Println(
            re.ReplaceAllString(
                target,
                replacement,
            ),
        )
        return
    }

    matchAndPrint(
        re,
        target,
    )
}

// Copyright (c) 2026 Senzdetta