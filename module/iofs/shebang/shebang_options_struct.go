// https://github.com/SenzdettaCore/blsys

package shebang

type shebangOptions struct {
    targetType string
    targetPath string
    maxDepth int
    hasMaxDepth bool
    lines lineRange
    setInterp string
    useEnv bool
    remove bool
}

// Copyright (c) 2026 Senzdetta