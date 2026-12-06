// https://github.com/SenzdettaCore/blsys

package find

import (
    "fmt"
    "os"
    "regexp"
    "strconv"
    "strings"
    "io/fs"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        searchPath string
        targetType string = "all"
        containsPattern string
        regexPattern string
        onlyBasename bool
        maxDepth int = -1
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--find":
                if i+1 < len(args) {
                    searchPath = args[i+1]
                    i++
                }
            case "--type":
                if i+1 < len(args) {
                    targetType = strings.ToLower(args[i+1])
                    i++
                }
            case "--contains":
                if i+1 < len(args) {
                    containsPattern = args[i+1]
                    i++
                } else {
                    utils.Error(
                        fmt.Errorf(
                            "--contains requires a pattern argument",
                        ),
                    )
                    return
                }
            case "--regex":
                if i+1 < len(args) {
                    regexPattern = args[i+1]
                    i++
                } else {
                    utils.Error(
                        fmt.Errorf(
                            "--regex requires a pattern argument",
                        ),
                    )
                    return
                }
            case "--maxdepth":
                if i+1 < len(args) {
                    val, err := strconv.Atoi(args[i+1])
                    if err != nil || val < 0 {
                        utils.Error(
                            fmt.Errorf(
                                "invalid --maxdepth value %q, must be a non-negative integer",
                                args[i+1],
                            ),
                        )
                        return
                    }
                    maxDepth = val
                    i++
                } else {
                    utils.Error(
                        fmt.Errorf(
                            "--maxdepth requires a numeric argument",
                        ),
                    )
                    return
                }
            case "--basename":
                onlyBasename = true
            default:
                if searchPath == "" && !strings.HasPrefix(
                    args[i], "-",
                ) {
                    searchPath = args[i]
                }
        }
    }

    if searchPath == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if containsPattern != "" && regexPattern != "" {
        utils.Error(
            fmt.Errorf(
                "--contains and --regex cannot be used together",
            ),
        )
        return
    }

    var compiledRegex *regexp.Regexp
    if regexPattern != "" {
        re, err := regexp.Compile(regexPattern)
        if err != nil {
            utils.Error(
                fmt.Errorf(
                    "invalid --regex pattern %q (%w)",
                    regexPattern,
                    err,
                ),
            )
            return
        }
        compiledRegex = re
    }

    cleanRoot := filepath.Clean(searchPath)

    err := filepath.WalkDir(
        cleanRoot, func(
            path string,
            d fs.DirEntry,
            err error,
        ) error {
            if err != nil {
                if d != nil && d.IsDir() {
                    return fs.SkipDir
                }
                return nil
            }

            if path == cleanRoot {
                return nil
            }

            relPath, err := filepath.Rel(cleanRoot, path)
            if err != nil {
                return nil
            }

            depth := len(
                strings.Split(
                    relPath,
                    string(filepath.Separator),
                ),
            )

            if maxDepth >= 0 && depth > maxDepth {
                if d.IsDir() {
                    return fs.SkipDir
                }
                return nil
            }

            info, err := d.Info()
            if err != nil {
                return nil
            }

            isDir := d.IsDir()
            isSymlink := (info.Mode() & os.ModeSymlink) != 0
            isFile := !isDir && !isSymlink

            matchType := false
            switch targetType {
                case "file":
                    if isFile {
                        matchType = true
                    }
                case "dir":
                    if isDir {
                        matchType = true
                    }
                case "symlink":
                    if isSymlink {
                        matchType = true
                    }
                case "all":
                    matchType = true
            }

            if !matchType {
                return nil
            }

            if containsPattern != "" {
                matchedBase, _ := filepath.Match(
                    containsPattern, d.Name(),
                )

                matchedFull, _ := filepath.Match(
                    containsPattern, path,
                )

                if !matchedBase && !matchedFull {
                    return nil
                }
            }

            if compiledRegex != nil {
                matchedBase := compiledRegex.MatchString(d.Name())
                matchedFull := compiledRegex.MatchString(path)

                if !matchedBase && !matchedFull {
                    return nil
                }
            }

            outputVal := path
            if onlyBasename {
                outputVal = filepath.Base(path)
            }

            fmt.Println(outputVal)
            return nil
        },
    )

    if err != nil {
        utils.Error(
            fmt.Errorf(
                "error walking path: %w",
                err,
            ),
        )
    }
}

// Copyright (c) 2026 Senzdetta