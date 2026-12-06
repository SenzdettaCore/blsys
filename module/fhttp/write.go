// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "time"
)

func (pw *progressWriter) Write(p []byte) (int, error) {
    n, err := pw.w.Write(p)
    pw.downloaded += int64(n)

    if pw.showBar {
        now := time.Now()
        if now.Sub(
            pw.lastDraw,
        ) >= 80*time.Millisecond || (pw.total > 0 && pw.downloaded >= pw.total) {
            pw.render()
            pw.lastDraw = now
        }
    }

    return n, err
}

// Copyright (c) 2026 Senzdetta