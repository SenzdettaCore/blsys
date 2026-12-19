// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "path"
    "path/filepath"
    "io/fs"
)

func loadEmbedded(name string, noExt bool) ([]byte, error) {
    fileName := appendShext(name, noExt)
    targetPath := path.Join(
        "scripts",
        filepath.ToSlash(fileName),
    )

    return fs.ReadFile(
        embeddedScripts, targetPath,
    )
}

// Copyright (c) 2026 Senzdetta