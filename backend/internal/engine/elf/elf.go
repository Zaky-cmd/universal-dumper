// Package elf is the ELF analysis engine entry point.
package elf

import (
	"universal-dumper/internal/analyzer/binary"
	"universal-dumper/internal/models"
)

// Analyze parses an ELF/SO image.
func Analyze(data []byte) (*models.Analysis, error) { return binary.ParseELF(data) }
