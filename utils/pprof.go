package utils

import (
	"os"
)

type ProfileType int

type PprofUtils struct {
	f       *os.File
	profile ProfileType
}

func NewPprofUtils(profile ProfileType, output string) *PprofUtils {
	_ = "STUB: not implemented"
	return nil
}

const (
	CPU ProfileType = iota
	HEAP
)

func (p *PprofUtils) StartProfile() { _ = "STUB: not implemented"; return }

func (p *PprofUtils) StopProfile() { _ = "STUB: not implemented"; return }
