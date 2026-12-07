// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "strings"
)

func matchLibtypeRulesWL(candidates ...string) string {
    rules := loadLibtypeRules(libType)

    for _, cand := range candidates {
        target := strings.ToLower(strings.TrimSpace(cand))
        if target == "" {
            continue
        }

        for _, rule := range rules {
            if matchWildcard(rule.pattern, target) {
                return rule.lib
            }
        }
    }

    return ""
}

// Copyright (c) 2026 Senzdetta