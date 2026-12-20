// https://github.com/SenzdettaCore/blsys

package chmod

import (
    "fmt"
    "os"
    "strconv"
    "strings"
    "io/fs"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        modeStr string
        target string
        recursive bool
        maxDepth int
        hasMaxDepth bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--mode":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }
                i++
                modeStr = strings.TrimSpace(args[i])
            case "--target":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }
                i++
                target = strings.TrimSpace(args[i])
            case "--recursive":
                recursive = true
                if i+1 < len(args) && !strings.HasPrefix(
                    args[i+1], "-",
                ) {
                    i++
                    md, err := strconv.Atoi(
                        strings.TrimSpace(args[i]),
                    )

                    if err != nil || md < 0 {
                        utils.Error(
                            fmt.Errorf(
                                "invalid recursive maxdepth value: %s",
                                args[i],
                            ),
                        )
                        os.Exit(1)
                    }

                    maxDepth = md
                    hasMaxDepth = true
                }
            default:
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--chmod %s",
                        args[i],
                    ),
                )
                os.Exit(1)
        }
    }

    if modeStr == "" || target == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    parsed, err := strconv.ParseUint(modeStr, 8, 32)
    if err != nil {
        utils.Error(
            fmt.Errorf(
                "invalid mode format %s (%w)",
                modeStr, err,
            ),
        )
        os.Exit(1)
    }

    fileMode := os.FileMode(parsed)
    cleanTarget := filepath.Clean(target)

    info, err := os.Stat(cleanTarget)
    if err != nil {
        runner(
            cleanTarget, modeStr,
            func() error {
                return err
            },
        )
        return
    }

    runner(
        cleanTarget, modeStr,
        func() error {
            return os.Chmod(
                cleanTarget, fileMode,
            )
        },
    )

    if !recursive || !info.IsDir() {
        return
    }

    walkErr := filepath.WalkDir(
        cleanTarget, func(
            path string,
            d fs.DirEntry,
            walkErr error,
        ) error {
            if walkErr != nil {
                return walkErr
            }

            if path == cleanTarget {
                return nil
            }

            rel, relErr := filepath.Rel(cleanTarget, path)
            if relErr != nil {
                return relErr
            }

            depth := len(
                strings.Split(
                    rel,
                    string(filepath.Separator),
                ),
            )

            if hasMaxDepth && depth > maxDepth {
                if d.IsDir() {
                    return filepath.SkipDir
                }
                return nil
            }

            runner(
                path, modeStr,
                func() error {
                    return os.Chmod(
                        path, fileMode,
                    )
                },
            )
            return nil
        },
    )

    if walkErr != nil {
        utils.Error(walkErr)
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta