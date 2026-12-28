// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "github.com/Senzdetta/Woofind/utils"
    "github.com/Senzdetta/Woofind/module/list"
)

type List struct{}
func (c List) Execute(args []string) {
    if len(args) < 3 {
        utils.MissingArgument()
        os.Exit(1)
    }

    list.Execute(os.Args[2])
}

// Copyright (c) 2026 Senzdetta