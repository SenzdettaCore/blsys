// https://github.com/SenzdettaCore/blsys

package head

import (
    "fmt"
    "io"
    "os"
    "strconv"
    "strings"
    "io/fs"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/color"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    var (
        targetType string
        targetPath string
        useStdin bool
        maxDepth = -1
        hasMaxDepth bool
        lineRaw string
        byteRaw string
        zeroTerm bool
        silent bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
        case "--type":
            if i+1 >= len(args) {
                invinput.MissingArgument()
                os.Exit(1)
            }

            i++
            targetType = strings.ToLower(
                strings.TrimSpace(args[i]),
            )
        case "--target":
            if i+1 >= len(args) {
                invinput.MissingArgument()
                os.Exit(1)
            }

            i++
            targetPath = strings.TrimSpace(args[i])
        case "--stdin":
            useStdin = true
        case "--maxdepth":
            if i+1 >= len(args) {
                invinput.MissingArgument()
                os.Exit(1)
            }

            i++
            md, err := strconv.Atoi(
                strings.TrimSpace(args[i]),
            )

            if err != nil || md < 0 {
                fmt.Fprintf(
                    os.Stderr,
                    "%s[!] %sInvalid maxdepth value: %s%s%s\n",
                    color.R, color.N, color.GG, args[i], color.N,
                )
                os.Exit(1)
            }

            maxDepth = md
            hasMaxDepth = true
        case "--line":
            if i+1 >= len(args) {
                invinput.MissingArgument()
                os.Exit(1)
            }

            i++
            lineRaw = args[i]
        case "--byte":
            if i+1 >= len(args) {
                invinput.MissingArgument()
                os.Exit(1)
            }

            i++
            byteRaw = args[i]
        case "--zero-terminated":
            zeroTerm = true
        case "--silent":
            silent = true
        default:
            invinput.InvalidOption(
                fmt.Sprintf(
                    "--head %s",
                    args[i],
                ),
            )
            os.Exit(1)
        }
    }

    var lineSpec, byteSpec sliceSpec
    var err error

    if lineRaw != "" {
        lineSpec, err = parseSliceSpec(lineRaw)
        if err != nil {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sInvalid line: %s%v%s\n",
                color.R, color.N, color.GG, err, color.N,
            )
            os.Exit(1)
        }
    }

    if byteRaw != "" {
        byteSpec, err = parseSliceSpec(byteRaw)
        if err != nil {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sInvalid byte: %s%v%s\n",
                color.R, color.N, color.GG, err, color.N,
            )
            os.Exit(1)
        }
    }

    if !lineSpec.enabled && !byteSpec.enabled {
        lineSpec = sliceSpec{
            enabled: true,
            count: 10,
        }
    }

    delim := byte('\n')
    if zeroTerm {
        delim = 0
    }

    transform := func(raw []byte) []byte {
        out := applyLineFilter(raw, lineSpec, delim)
        return applyByteFilter(out, byteSpec)
    }

    if useStdin {
        if hasMaxDepth || targetType != "" || targetPath != "" {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sOption: %s--stdin %scannot be combined with %s--type%s, %s--target%s, or %s--maxdepth%s\n",
                color.R, color.N, color.GG, color.N, color.GG,
                color.N, color.GG, color.N, color.GG, color.N,
            )
            os.Exit(1)
        }

        raw, readErr := io.ReadAll(os.Stdin)
        if readErr != nil {
            utils.Error(readErr)
            os.Exit(1)
        }

        _, _ = os.Stdout.Write(transform(raw))
        return
    }

    if targetType == "" || targetPath == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if targetType != "file" && targetType != "folder" {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sInvalid type: %s%s%s\n",
            color.R, color.N, color.GG, targetType, color.N,
        )
        os.Exit(1)
    }

    if hasMaxDepth && targetType != "folder" {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sOption: %s--maxdepth %scan only be used with %s--type folder%s\n",
            color.R, color.N, color.GG, color.N, color.GG, color.N,
        )
        os.Exit(1)
    }

    if targetType == "file" {
        raw, readErr := os.ReadFile(targetPath)
        if readErr != nil {
            utils.Error(readErr)
            os.Exit(1)
        }

        _, _ = os.Stdout.Write(transform(raw))
        return
    }

    cleanRoot := filepath.Clean(targetPath)
    first := true

    walkErr := filepath.WalkDir(
        cleanRoot, func(
            path string,
            d fs.DirEntry,
            err error,
        ) error {
            if err != nil {
                return err
            }

            if path == cleanRoot {
                return nil
            }

            rel, relErr := filepath.Rel(cleanRoot, path)
            if relErr != nil {
                return relErr
            }

            depth := len(
                strings.Split(
                    rel,
                    string(filepath.Separator),
                ),
            )

            if d.IsDir() {
                if hasMaxDepth && depth >= maxDepth {
                    return filepath.SkipDir
                }
                return nil
            }

            if hasMaxDepth && depth > maxDepth {
                return nil
            }

            if !d.Type().IsRegular() {
                return nil
            }

            raw, readErr := os.ReadFile(path)
            if readErr != nil {
                return readErr
            }

            out := transform(raw)

            if !silent {
                if !first {
                    fmt.Println()
                }

                fmt.Printf(
                    "%s%s%s:\n",
                    color.CC, path, color.N,
                )
            }

            first = false

            _, _ = os.Stdout.Write(out)
            if (!silent &&
                (len(out) == 0 ||
                    out[len(out)-1] != '\n')) {
                        fmt.Println()
            }

            return nil
        },
    )

    if walkErr != nil {
        utils.Error(walkErr)
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta