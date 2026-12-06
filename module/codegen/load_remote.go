// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "fmt"
    "io"
    "strings"
    "path"
    "time"
    "net/http"
)

func loadRemote(rawURL string, noExt bool) ([]byte, error) {
    url := rawURL
    if !strings.HasPrefix(
        url, "https://",
    ) && !strings.HasPrefix(
        url, "http://",
    ) {
        url = "https://" + url
    }

    if !noExt {
        pathPart := url
        if idx := strings.IndexAny(pathPart, "?#"); idx != -1 {
            pathPart = pathPart[:idx]
        }

        if path.Ext(pathPart) == "" {
            if idx := strings.IndexAny(url, "?#"); idx != -1 {
                url = url[:idx] + ".sh" + url[idx:]
            } else {
                url = url + ".sh"
            }
        }
    }

    client := &http.Client{
        Timeout: 15 * time.Second,
    }

    resp, err := client.Get(url)
    if err != nil {
        return nil, fmt.Errorf(
            "request failed: %w",
            err,
        )
    }
    defer resp.Body.Close()

    if (resp.StatusCode < http.StatusOK ||
        resp.StatusCode >= http.StatusMultipleChoices) {
            return nil, fmt.Errorf(
                "unexpected HTTP status: %s",
                resp.Status,
            )
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf(
            "failed reading response body: %w",
            err,
        )
    }

    return body, nil
}

// Copyright (c) 2026 Senzdetta