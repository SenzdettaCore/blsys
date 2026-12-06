// https://github.com/SenzdettaCore/blsys

package regex

import (
    "regexp"
    "fmt"
)

func matchAndPrint(re *regexp.Regexp, target string) {
    matches := re.FindAllString(target, -1)
    if len(matches) == 0 {
        return
    }

    for _, m := range matches {
        fmt.Println(m)
    }
}

// Copyright (c) 2026 Senzdetta