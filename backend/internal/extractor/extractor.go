// Package extractor orchestrates static analysis of an uploaded file:
// it dispatches by magic bytes to the ELF/PE/DEX/IL2CPP/Mono engines and,
// for APKs, unpacks (in memory, size-capped) and analyses the contained
// native libraries, DEX files, manifest and Unity payloads. Uploaded
// binaries are never executed.
package extractor

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"universal-dumper/internal/analyzer/binary"
	"universal-dumper/internal/analyzer/metadata"
	"universal-dumper/internal/engine/elf"
	"universal-dumper/internal/engine/il2cpp"
	"universal-dumper/internal/engine/mono"
	"universal-dumper/internal/models"
)

// ProgressFunc reports (progress 0-100, stage).
type ProgressFunc func(progress int, stage string)

const maxComponentBytes = 256 << 20 // per APK entry safety cap

// DetectKind classifies data by magic bytes: elf|pe|dex|apk|il2cpp-metadata|unknown.
func DetectKind(data []byte) string {
	switch {
	case len(data) >= 4 && data[0] == 0x7f && string(data[1:4]) == "ELF":
		return "elf"
	case len(data) >= 2 && data[0] == 'M' && data[1] == 'Z':
		return "pe"
	case len(data) >= 4 && string(data[0:4]) == "dex\n":
		return "dex"
	case len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 3 && data[3] == 4:
		return "apk"
	case len(data) >= 4 && data[0] == 0xAF && data[1] == 0x1B && data[2] == 0xB1 && data[3] == 0xFA:
		return "il2cpp-metadata"
	}
	return "unknown"
}

// Analyze runs the full static analysis for one file's bytes.
func Analyze(ctx context.Context, fileName string, data []byte, analysisType string, progress ProgressFunc) (*models.Job, error) {
	if progress == nil {
		progress = func(int, string) {}
	}
	progress(10, "Membaca file")
	kind := DetectKind(data)
	var parts []*models.Analysis
	var format, engine string

	switch kind {
	case "elf":
		progress(35, "Mem-parse ELF")
		a, err := elf.Analyze(data)
		if err != nil {
			return nil, err
		}
		parts = append(parts, a)
		format, engine = a.BinaryFormat, a.Engine
	case "pe":
		progress(35, "Mem-parse PE")
		a, err := binary.ParsePE(data)
		if err != nil {
			return nil, err
		}
		parts = append(parts, a)
		format, engine = a.BinaryFormat, a.Engine
		if a.IsManaged {
			progress(55, "Mengekstrak metadata .NET/Mono")
			if m, err := mono.AnalyzeAssembly(data); err == nil {
				parts = append(parts, m)
			} else {
				a.Warnings = append(a.Warnings, "metadata Mono gagal dibaca: "+err.Error())
			}
		}
	case "dex":
		progress(35, "Mem-parse DEX")
		a, err := binary.ParseDEX(data)
		if err != nil {
			return nil, err
		}
		parts = append(parts, a)
		format, engine = a.BinaryFormat, a.Engine
	case "il2cpp-metadata":
		progress(35, "Mem-parse global-metadata.dat")
		a, err := il2cpp.AnalyzeMetadata(data)
		if err != nil {
			return nil, err
		}
		parts = append(parts, a)
		format, engine = a.BinaryFormat, a.Engine
	case "apk":
		progress(25, "Membuka APK")
		apkParts, apkFormat, apkEngine, err := analyzeAPK(ctx, data, progress)
		if err != nil {
			return nil, err
		}
		parts, format, engine = apkParts, apkFormat, apkEngine
	default:
		return nil, fmt.Errorf("format file tidak dikenal (magic bytes tidak cocok dengan ELF/PE/DEX/APK/metadata)")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	progress(75, "Menggabungkan hasil")
	job := merge(fileName, parts)
	job.Summary.BinaryFormat = format
	if engine != "" {
		job.Summary.Engine = engine
	}
	// Honour an explicit analysisType as a label when detection is generic.
	switch analysisType {
	case "il2cpp":
		if job.Summary.Engine == "" || job.Summary.Engine == "Native" {
			job.Summary.Engine = "Unity IL2CPP (diminta pengguna; indikator tidak terkonfirmasi)"
		}
	case "mono":
		if !job.IsManaged {
			job.Summary.DetectionReport = append(job.Summary.DetectionReport,
				"Analisis Mono diminta tetapi target bukan assembly .NET terkelola")
		}
	case "non-unity":
		if strings.Contains(job.Summary.Engine, "Unity") {
			job.Summary.DetectionReport = append(job.Summary.DetectionReport,
				"Analisis non-Unity diminta tetapi indikator Unity ditemukan")
		}
	case "protection":
		job.Summary.DetectionReport = append(job.Summary.DetectionReport,
			"Fokus analisis: perlindungan (deteksi saja)")
	}
	if job.Summary.Engine == "" {
		job.Summary.Engine = "Native"
	}
	if job.Summary.ApplicationName == "" {
		job.Summary.ApplicationName = strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	}
	progress(85, "Menganalisis perlindungan")
	return job, nil
}

func analyzeAPK(ctx context.Context, data []byte, progress ProgressFunc) ([]*models.Analysis, string, string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, "", "", fmt.Errorf("APK bukan ZIP yang valid: %w", err)
	}
	head := models.NewAnalysis()
	head.BinaryFormat = "APK (ZIP)"
	head.Detection = append(head.Detection, fmt.Sprintf("APK berisi %d entri", len(zr.File)))
	var parts []*models.Analysis
	parts = append(parts, head)
	engine := ""
	hasIL2CPP, hasMono := false, false
	abi := ""

	readEntry := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, maxComponentBytes))
	}

	// Deterministic order: manifest, dex, libs, metadata, managed dlls.
	var manifests, dexes, libs, metadatas, dlls []*zip.File
	for _, f := range zr.File {
		name := f.Name
		switch {
		case name == "AndroidManifest.xml":
			manifests = append(manifests, f)
		case strings.HasSuffix(name, ".dex") && !strings.Contains(name, "/"):
			dexes = append(dexes, f)
		case strings.HasPrefix(name, "lib/") && strings.HasSuffix(name, ".so"):
			libs = append(libs, f)
		case strings.HasSuffix(name, "global-metadata.dat"):
			metadatas = append(metadatas, f)
			hasIL2CPP = true
		case strings.HasSuffix(strings.ToLower(name), ".dll"):
			dlls = append(dlls, f)
			if strings.Contains(name, "Assembly-CSharp") || strings.Contains(name, "Managed/") {
				hasMono = true
			}
		}
		if strings.Contains(name, "libil2cpp.so") {
			hasIL2CPP = true
		}
	}
	sortFiles(dexes)
	sortFiles(libs)
	sortFiles(dlls)

	for _, f := range manifests {
		if b, err := readEntry(f); err == nil {
			strs, pkg := metadata.ParseAXMLStrings(b)
			head.Strings = append(head.Strings, strs...)
			if pkg != "" {
				head.PackageName = pkg
				head.Detection = append(head.Detection,
					"Package name (heuristik string pool manifest): "+pkg)
			} else {
				head.Detection = append(head.Detection,
					"Package name tidak berhasil ditebak dari string pool manifest")
			}
		}
	}
	for _, f := range dexes {
		if err := ctx.Err(); err != nil {
			return nil, "", "", err
		}
		progress(40, "Mem-parse "+f.Name)
		b, err := readEntry(f)
		if err != nil {
			head.Warnings = append(head.Warnings, "gagal membaca "+f.Name)
			continue
		}
		if a, err := binary.ParseDEX(b); err == nil {
			a.Detection = append([]string{"Komponen: " + f.Name}, a.Detection...)
			parts = append(parts, a)
		} else {
			head.Warnings = append(head.Warnings, f.Name+": "+err.Error())
		}
	}
	for _, f := range libs {
		if err := ctx.Err(); err != nil {
			return nil, "", "", err
		}
		progress(55, "Mem-parse "+f.Name)
		parts2 := strings.Split(f.Name, "/")
		if len(parts2) >= 3 && abi == "" {
			abi = parts2[1]
		}
		b, err := readEntry(f)
		if err != nil {
			head.Warnings = append(head.Warnings, "gagal membaca "+f.Name)
			continue
		}
		if a, err := elf.Analyze(b); err == nil {
			a.Detection = append([]string{"Komponen: " + f.Name}, a.Detection...)
			parts = append(parts, a)
		} else {
			head.Warnings = append(head.Warnings, f.Name+": "+err.Error())
		}
	}
	for _, f := range metadatas {
		progress(65, "Mem-parse global-metadata.dat")
		b, err := readEntry(f)
		if err != nil {
			continue
		}
		if a, err := il2cpp.AnalyzeMetadata(b); err == nil {
			a.Detection = append([]string{"Komponen: " + f.Name}, a.Detection...)
			parts = append(parts, a)
		} else {
			head.Warnings = append(head.Warnings, f.Name+": "+err.Error())
			head.MetadataVersion = 0
			head.MetadataValid = false
		}
	}
	for _, f := range dlls {
		if err := ctx.Err(); err != nil {
			return nil, "", "", err
		}
		progress(70, "Mem-parse "+f.Name)
		b, err := readEntry(f)
		if err != nil {
			continue
		}
		if a, err := binary.ParsePE(b); err == nil {
			a.Detection = append([]string{"Komponen: " + f.Name}, a.Detection...)
			parts = append(parts, a)
			if a.IsManaged {
				if m, err := mono.AnalyzeAssembly(b); err == nil {
					parts = append(parts, m)
				}
			}
		}
	}
	if abi != "" {
		head.Architecture = abi
		head.Detection = append(head.Detection, "ABI native: "+abi)
	}
	switch {
	case hasIL2CPP:
		engine = "Unity IL2CPP"
		head.Detection = append(head.Detection, "Unity IL2CPP terdeteksi (libil2cpp.so/global-metadata.dat)")
	case hasMono:
		engine = "Unity Mono"
		head.Detection = append(head.Detection, "Unity Mono terdeteksi (Assembly-CSharp/Managed DLL)")
	default:
		engine = "Android (DEX/Native)"
	}
	return parts, "APK (ZIP)", engine, nil
}

func sortFiles(fs []*zip.File) {
	sort.Slice(fs, func(i, j int) bool { return fs[i].Name < fs[j].Name })
}

// merge combines partial analyses into one Job, deduplicating classes and
// recomputing per-class member counts.
func merge(fileName string, parts []*models.Analysis) *models.Job {
	job := &models.Job{
		FileName:        fileName,
		MetadataVersion: -1,
		Classes:         []models.Class{},
		Methods:         []models.Method{},
		Fields:          []models.Field{},
		Offsets:         []models.Offset{},
		Strings:         []string{},
		Sections:        []models.SectionInfo{},
		Imports:         []string{},
		Warnings:        []string{},
	}
	classIdx := map[string]int{}
	addClass := func(c models.Class) {
		if c.Name == "" {
			return
		}
		key := c.Namespace + "|" + c.Name
		if i, ok := classIdx[key]; ok {
			if c.FieldCount > job.Classes[i].FieldCount {
				job.Classes[i].FieldCount = c.FieldCount
			}
			if c.MethodCount > job.Classes[i].MethodCount {
				job.Classes[i].MethodCount = c.MethodCount
			}
			return
		}
		classIdx[key] = len(job.Classes)
		job.Classes = append(job.Classes, c)
	}
	stringSeen := map[string]bool{}
	for _, p := range parts {
		if p.Engine != "" && job.Summary.Engine == "" {
			job.Summary.Engine = p.Engine
		}
		if p.Architecture != "" && job.Summary.Architecture == "" {
			job.Summary.Architecture = p.Architecture
		}
		if p.PackageName != "" && job.Summary.PackageName == "" {
			job.Summary.PackageName = p.PackageName
		}
		if p.ApplicationName != "" && job.Summary.ApplicationName == "" {
			job.Summary.ApplicationName = p.ApplicationName
		}
		if job.Summary.EntryPoint == "" && p.EntryPoint != 0 {
			job.Summary.EntryPoint = binary.Hex(p.EntryPoint)
		}
		if job.Summary.ImageBase == "" && p.ImageBase != 0 {
			job.Summary.ImageBase = binary.Hex(p.ImageBase)
		}
		job.Summary.SectionCount += p.SectionCount
		job.Summary.SymbolCount += p.SymbolCount
		job.Summary.DetectionReport = append(job.Summary.DetectionReport, p.Detection...)
		job.Warnings = append(job.Warnings, p.Warnings...)
		job.Sections = append(job.Sections, p.Sections...)
		job.Imports = append(job.Imports, p.Imports...)
		job.SymbolNames = append(job.SymbolNames, p.SymbolNames...)
		if p.HasSymtab {
			job.HasSymtab = true
		}
		if p.IsManaged {
			job.IsManaged = true
		}
		if p.MetadataVersion >= 0 {
			job.MetadataVersion = p.MetadataVersion
			job.MetadataValid = p.MetadataValid
		}
		for _, c := range p.Classes {
			addClass(c)
		}
		job.Methods = append(job.Methods, p.Methods...)
		job.Fields = append(job.Fields, p.Fields...)
		job.Offsets = append(job.Offsets, p.Offsets...)
		for _, s := range p.Strings {
			if !stringSeen[s] && len(job.Strings) < 10000 {
				stringSeen[s] = true
				job.Strings = append(job.Strings, s)
			}
		}
	}
	// Classes implied by methods/fields.
	for _, m := range job.Methods {
		if m.ClassName != "" {
			addClass(models.Class{Name: m.ClassName, Namespace: m.Namespace})
		}
	}
	for _, f := range job.Fields {
		if f.ClassName != "" {
			addClass(models.Class{Name: f.ClassName, Namespace: f.Namespace})
		}
	}
	// Recompute member counts (keep larger parser-provided counts).
	methodCounts := map[string]int{}
	for _, m := range job.Methods {
		methodCounts[m.Namespace+"|"+m.ClassName]++
	}
	fieldCounts := map[string]int{}
	for _, f := range job.Fields {
		fieldCounts[f.Namespace+"|"+f.ClassName]++
	}
	for i := range job.Classes {
		key := job.Classes[i].Namespace + "|" + job.Classes[i].Name
		if methodCounts[key] > job.Classes[i].MethodCount {
			job.Classes[i].MethodCount = methodCounts[key]
		}
		if fieldCounts[key] > job.Classes[i].FieldCount {
			job.Classes[i].FieldCount = fieldCounts[key]
		}
	}
	sort.Slice(job.Classes, func(i, j int) bool {
		if job.Classes[i].Namespace != job.Classes[j].Namespace {
			return job.Classes[i].Namespace < job.Classes[j].Namespace
		}
		return job.Classes[i].Name < job.Classes[j].Name
	})
	if job.Summary.EntryPoint == "" {
		job.Summary.EntryPoint = "0x0"
	}
	if job.Summary.ImageBase == "" {
		job.Summary.ImageBase = "0x0"
	}
	if job.Summary.DetectionReport == nil {
		job.Summary.DetectionReport = []string{}
	}
	job.Summary.StringCount = len(job.Strings)
	job.Summary.ClassCount = len(job.Classes)
	job.Summary.MethodCount = len(job.Methods)
	job.Summary.FieldCount = len(job.Fields)
	job.Counts = map[string]int{
		"classes": len(job.Classes), "methods": len(job.Methods),
		"fields": len(job.Fields), "offsets": len(job.Offsets),
		"strings": len(job.Strings), "sections": job.Summary.SectionCount,
		"symbols": job.Summary.SymbolCount,
	}
	return job
}
