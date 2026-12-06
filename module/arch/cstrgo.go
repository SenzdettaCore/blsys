// https://github.com/SenzdettaCore/blsys

package arch

func cstrgo[T ~int8 | ~uint8](b []T) string {
    buf := make([]byte, 0, len(b))
    for _, ch := range b {
        if ch == 0 {
            break
        }
        buf = append(buf, byte(ch))
    }
    return string(buf)
}

// Copyright (c) 2026 Senzdetta