// https://github.com/SenzdettaCore/blsys

package shebang

func (r lineRange) contains(lineNum int) bool {
    if !r.enabled {
        return true
    }

    return lineNum >= r.start && lineNum <= r.end
}

// Copyright (c) 2026 Senzdetta