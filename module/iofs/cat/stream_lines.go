// https://github.com/SenzdettaCore/blsys

package cat

import (
    "io"
    "bufio"
    "fmt"
    "strings"
)

func streamLines(
    r io.Reader,
    sourceName string,
    opts showOptions, lineNumber bool,
) error {
    reader := bufio.NewReader(r)
    lineIdx := 1

    for {
        rawLine, readErr := reader.ReadString('\n')
        if len(rawLine) == 0 && readErr != nil {
            if readErr == io.EOF {
                break
            }

            return fmt.Errorf(
                "failed reading %s (%w)",
                sourceName,
                readErr,
            )
        }

        hasNewline := strings.HasSuffix(rawLine, "\n")
        content := strings.TrimSuffix(rawLine, "\n")

        out := transformLine(content, hasNewline, opts)
        if lineNumber {
            fmt.Printf(
                "%6d  %s",
                lineIdx, out,
            )
            lineIdx++
        } else {
            fmt.Print(out)
        }

        if readErr == io.EOF {
            break
        }
    }

    return nil
}

// Copyright (c) 2026 Senzdetta