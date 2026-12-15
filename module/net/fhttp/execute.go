// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "fmt"
    "os"
    "net/url"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        rawURL string
        output string
        noPGBar bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--output":
                if i+1 >= len(args) || (len(
                    args[i+1],
                ) > 1 && args[i+1][:2] == "--") {
                    invinput.MissingArgument()
                    os.Exit(1)
                }
                i++
                output = args[i]
            case "--nopgbar":
                noPGBar = true
            default:
                if len(
                    args[i],
                ) > 0 && args[i][0] != '-' && rawURL == "" {
                    rawURL = args[i]
                } else {
                    invinput.InvalidOption(
                        fmt.Sprintf(
                            "--fhttp %s",
                            args[i],
                        ),
                    )
                    os.Exit(1)
                }
        }
    }

    if rawURL == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    parsedURL, err := url.ParseRequestURI(rawURL)
    if (err != nil ||
        (parsedURL.Scheme != "http" &&
            parsedURL.Scheme != "https") ||
        parsedURL.Host == "") {
            utils.Error(
                fmt.Errorf(
                    "invalid url: %s",
                    rawURL,
                ),
            )
    }

    runner(
        parsedURL.String(),
        output, noPGBar,
    )
}

// Copyright (c) 2026 Senzdetta