// https://github.com/SenzdettaCore/blsys

package head

func applyByteFilter(
    data []byte,
    byteSpec sliceSpec,
) []byte {
    if !byteSpec.enabled || len(data) == 0 {
        return data
    }

    total := len(data)
    if byteSpec.hasRange {
        sIdx := byteSpec.start - 1
        eIdx := byteSpec.end

        if sIdx < 0 {
            sIdx = 0
        }

        if eIdx > total {
            eIdx = total
        }

        if sIdx >= eIdx {
            return nil
        }

        return data[sIdx:eIdx]
    }

    if byteSpec.fromEnd {
        keep := total - byteSpec.count
        if keep <= 0 {
            return nil
        }
        return data[:keep]
    }

    take := byteSpec.count
    if take > total {
        take = total
    }

    return data[:take]
}

// Copyright (c) 2026 Senzdetta