// https://github.com/Senzdetta/Woofind

package console

import (
    "github.com/Senzdetta/Woofind/module/selfuninstall"
)

type Selfuninstall struct{}
func (c Selfuninstall) Execute(args []string) {
    selfuninstall.Execute()
}

// Copyright (c) 2026 Senzdetta