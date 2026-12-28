// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "github.com/Senzdetta/Woofind/utils"
    "github.com/Senzdetta/Woofind/module/dumpstring"
)

type Dumpstring struct{}
func (c Dumpstring) Execute(args []string) {
    if len(args) < 3 {
        utils.MissingArgument()
        os.Exit(1)
    }

    dumpstring.Execute(args[2])
}

// Copyright (c) 2026 Senzdetta