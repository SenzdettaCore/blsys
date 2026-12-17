// https://github.com/SenzdettaCore/blsys

package head

func applyLineFilter(
    data []byte,
    lineSpec sliceSpec, delim byte,
) []byte {
    if !lineSpec.enabled {
        return data
    }

    if len(data) == 0 {
        return nil
    }

    var records [][]byte
    start := 0

    for i := 0; i < len(data); i++ {
        if data[i] == delim {
            records = append(
                records,
                data[start:i+1],
            )
            start = i + 1
        }
    }

    if start < len(data) {
        records = append(
            records,
            data[start:],
        )
    }

    total := len(records)
    if total == 0 {
        return nil
    }

    var selected [][]byte
    if lineSpec.hasRange {
        sIdx := lineSpec.start - 1
        eIdx := lineSpec.end

        if sIdx < 0 {
            sIdx = 0
        }

        if eIdx > total {
            eIdx = total
        }

        if sIdx < eIdx {
            selected = records[sIdx:eIdx]
        }
    } else if lineSpec.fromEnd {
        keep := total - lineSpec.count
        if keep > 0 {
            selected = records[:keep]
        }
    } else {
        take := lineSpec.count
        if take > total {
            take = total
        }
        selected = records[:take]
    }

    var out []byte
    for _, rec := range selected {
        out = append(out, rec...)
    }

    return out
}

// Copyright (c) 2026 Senzdetta