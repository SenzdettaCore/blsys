// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "fmt"
    "os"
    "strings"
    "io/fs"
    "path/filepath"
)

func processShebangFolder(
    root string,
    opts shebangOptions, newShebang string,
) error {
    info, err := os.Stat(root)
    if err != nil {
        return err
    }

    if !info.IsDir() {
        return fmt.Errorf(
            "target is not a directory (%s)",
            root,
        )
    }

    cleanRoot := filepath.Clean(root)
    return filepath.WalkDir(
        cleanRoot, func(
            path string,
            d fs.DirEntry, walkErr error,
        ) error {
            if walkErr != nil {
                return walkErr
            }

            if path == cleanRoot {
                return nil
            }

            rel, err := filepath.Rel(cleanRoot, path)
            if err != nil {
                return err
            }

            depth := len(
                strings.Split(
                    rel, string(filepath.Separator),
                ),
            )

            if d.IsDir() {
                if opts.hasMaxDepth && depth >= opts.maxDepth {
                    return filepath.SkipDir
                }
                return nil
            }

            if opts.hasMaxDepth && depth > opts.maxDepth {
                return nil
            }

            if !d.Type().IsRegular() {
                return nil
            }

            return processShebangFile(
                path, opts, newShebang,
            )
        },
    )
}

// Copyright (c) 2026 Senzdetta