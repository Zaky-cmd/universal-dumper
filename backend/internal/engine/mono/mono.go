// Package mono is the Unity Mono / .NET engine entry point.
package mono

import (
	"universal-dumper/internal/analyzer/metadata"
	"universal-dumper/internal/models"
)

// AnalyzeAssembly extracts .NET metadata string heaps from a managed DLL.
func AnalyzeAssembly(data []byte) (*models.Analysis, error) {
	return metadata.ParseMonoMetadata(data)
}
