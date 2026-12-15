// https://github.com/SenzdettaCore/blsys

package libtype

func matchWildcard(pattern, text string) bool {
    pIdx, tIdx := 0, 0
    starIdx, matchIdx := -1, 0

    for tIdx < len(text) {
        if pIdx < len(pattern) && pattern[pIdx] == text[tIdx] {
            pIdx++
            tIdx++
        } else if pIdx < len(pattern) && pattern[pIdx] == '*' {
            starIdx = pIdx
            matchIdx = tIdx
            pIdx++
        } else if starIdx != -1 {
            pIdx = starIdx + 1
            matchIdx++
            tIdx = matchIdx
        } else {
            return false
        }
    }

    for pIdx < len(pattern) && pattern[pIdx] == '*' {
        pIdx++
    }

    return pIdx == len(pattern)
}

// Copyright (c) 2026 Senzdetta