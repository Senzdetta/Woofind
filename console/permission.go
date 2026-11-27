// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "strconv"
    "strings"
    "github.com/Senzdetta/Woofind/module/permission"
    "github.com/Senzdetta/Woofind/utils/invinput"
)

type Permission struct{}
func (c Permission) Execute(args []string) {
    if len(args) < 3 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    targetPath := args[2]
    permList := ""
    threads := 100

    for i := 3; i < len(args); i++ {
        switch args[i] {
            case "--threads":
                if i+1 < len(args) {
                    t, err := strconv.Atoi(args[i+1])
                    if err == nil && t > 0 {
                        threads = t
                    }
                    i++
                }
            default:
                if (permList == "" &&
                    !strings.HasPrefix(args[i], "--")) {
                        permList = args[i]
                }
        }
    }

    permission.Execute(
        targetPath,
        permList,
        threads,
    )
}

// Copyright (c) 2026 Senzdetta