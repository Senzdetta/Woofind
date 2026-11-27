// https://github.com/Senzdetta/Woofind

package console

import (
    "github.com/Senzdetta/Woofind/module/help"
)

type Help struct{}
func (c Help) Execute(args []string) {
    help.Execute()
}

// Copyright (c) 2026 Senzdetta