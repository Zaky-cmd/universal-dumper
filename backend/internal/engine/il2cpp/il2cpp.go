// Package il2cpp is the Unity IL2CPP engine entry point: metadata header
// and string heaps plus libil2cpp.so symbols (via the ELF engine).
package il2cpp

import (
	"universal-dumper/internal/analyzer/metadata"
	"universal-dumper/internal/models"
)

// AnalyzeMetadata parses global-metadata.dat (header + string heaps;
// version-dependent tables are reported as a limitation, never invented).
func AnalyzeMetadata(data []byte) (*models.Analysis, error) {
	return metadata.ParseIL2CPPMetadata(data)
}
