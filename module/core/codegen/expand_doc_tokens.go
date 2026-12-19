// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "strings"
)

func expandDocTokens(line string) string {
    var b strings.Builder
    b.Grow(len(line))

    for i := 0; i < len(line); {
        if line[i] == '\\' {
            bsStart := i
            for i < len(line) && line[i] == '\\' {
                i++
            }
            bsCount := i - bsStart

            if i < len(line) && line[i] == '{' {
                if closeIdx := strings.IndexByte(
                    line[i+1:], '}',
                ); closeIdx != -1 {
                    token := line[i+1 : i+1+closeIdx]
                    if _, isColor := docColorMap[token]; isColor {
                        if bsCount%2 == 1 {
                            b.WriteString(
                                strings.Repeat(
                                    "\\",
                                    bsCount-1,
                                ),
                            )

                            b.WriteByte('{')
                            b.WriteString(token)
                            b.WriteByte('}')
                            i = i + 1 + closeIdx + 1

                            continue
                        }

                        b.WriteString(
                            strings.Repeat(
                                "\\",
                                bsCount/2,
                            ),
                        )

                        b.WriteString(docColorMap[token])
                        i = i + 1 + closeIdx + 1

                        continue
                    }
                }
            }

            b.WriteString(
                strings.Repeat(
                    "\\",
                    bsCount,
                ),
            )

            continue
        }

        if line[i] == '{' {
            if closeIdx := strings.IndexByte(
                line[i+1:], '}',
            ); closeIdx != -1 {
                token := line[i+1 : i+1+closeIdx]
                if code, ok := docColorMap[token]; ok {
                    b.WriteString(code)
                    i = i + 1 + closeIdx + 1
                    continue
                }
            }
        }

        b.WriteByte(line[i])
        i++
    }

    return b.String()
}

// Copyright (c) 2026 Senzdetta