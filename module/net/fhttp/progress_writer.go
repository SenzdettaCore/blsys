// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "io"
    "time"
)

type progressWriter struct {
    w io.Writer
    total int64
    downloaded int64
    showBar bool
    lastDraw time.Time
    spinIdx int
}

// Copyright (c) 2026 Senzdetta