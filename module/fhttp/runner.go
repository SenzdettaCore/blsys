// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "fmt"
    "io"
    "os"
    "time"
    "path/filepath"
    "net/http"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func runner(targetURL, outputPath string, noPGBar bool) {
    saveToFile := outputPath != ""
    showBar := saveToFile && !noPGBar

    if showBar {
        fmt.Printf(
            "%s[*] %sDownloading: %s%s %s-> %s%s%s\n",
            color.B, color.N, color.GG, targetURL, color.DG, color.GG, outputPath, color.N,
        )
    }

    client := &http.Client{
        Timeout: 0,
    }

    resp, err := client.Get(targetURL)
    if err != nil {
        utils.Error(
            fmt.Errorf(
                "request failed: %w",
                err,
            ),
        )
    }

    defer resp.Body.Close()
    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
        utils.Error(
            fmt.Errorf(
                "http status %d (%s)",
                resp.StatusCode,
                http.StatusText(resp.StatusCode),
            ),
        )
    }

    if !saveToFile {
        if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
            utils.Error(
                fmt.Errorf(
                    "stream failed: %w",
                    err,
                ),
            )
        }
        return
    }

    dir := filepath.Dir(outputPath)
    if dir != "" && dir != "." {
        if err := os.MkdirAll(dir, 0755); err != nil {
            utils.Error(
                fmt.Errorf(
                    "cannot create output directory: %w",
                    err,
                ),
            )
        }
    }

    tmpFile, err := os.CreateTemp(dir, ".fhttp-*.tmp")
    if err != nil {
        utils.Error(
            fmt.Errorf(
                "cannot create temp file: %w",
                err,
            ),
        )
    }

    tmpName := tmpFile.Name()
    cleanup := func() {
        _ = tmpFile.Close()
        _ = os.Remove(tmpName)
    }

    pw := &progressWriter{
        w: tmpFile,
        total: resp.ContentLength,
        showBar: showBar,
        lastDraw: time.Now().Add(-time.Second),
    }

    if _, err := io.Copy(pw, resp.Body); err != nil {
        if showBar {
            fmt.Println()
        }

        cleanup()

        utils.Error(
            fmt.Errorf(
                "download interrupted: %w",
                err,
            ),
        )
    }

    if showBar {
        pw.render()
        fmt.Println()
    }

    if err := tmpFile.Close(); err != nil {
        _ = os.Remove(tmpName)
        utils.Error(
            fmt.Errorf(
                "failed closing temp file: %w",
                err,
            ),
        )
    }

    if err := os.Rename(tmpName, outputPath); err != nil {
        _ = os.Remove(tmpName)
        utils.Error(
            fmt.Errorf(
                "failed saving output file: %w",
                err,
            ),
        )
    }

    if showBar {
        fmt.Printf(
            "%s[+] %sSaved: %s%s%s\n",
            color.B, color.N, color.GG, outputPath, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta