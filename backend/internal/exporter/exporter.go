// Package exporter renders analysis results as txt/json/csv/hpp and the
// raw C++-style dump text.
package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"universal-dumper/internal/models"
)

// RawDump renders a C++/HPP-style dump from real recovered data.
func RawDump(j *models.Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Universal Dumper - raw dump\n// File: %s\n// Engine: %s | Format: %s | Arch: %s\n// Classes: %d  Methods: %d  Fields: %d\n\n",
		j.FileName, j.Summary.Engine, j.Summary.BinaryFormat, j.Summary.Architecture,
		len(j.Classes), len(j.Methods), len(j.Fields))
	for _, line := range j.Summary.DetectionReport {
		fmt.Fprintf(&b, "// %s\n", line)
	}
	b.WriteString("\n")

	methodsByClass := map[string][]models.Method{}
	var freeMethods []models.Method
	for _, m := range j.Methods {
		if m.ClassName == "" {
			freeMethods = append(freeMethods, m)
		} else {
			k := m.Namespace + "|" + m.ClassName
			methodsByClass[k] = append(methodsByClass[k], m)
		}
	}
	fieldsByClass := map[string][]models.Field{}
	for _, f := range j.Fields {
		k := f.Namespace + "|" + f.ClassName
		fieldsByClass[k] = append(fieldsByClass[k], f)
	}

	for _, c := range j.Classes {
		k := c.Namespace + "|" + c.Name
		if c.Namespace != "" {
			fmt.Fprintf(&b, "namespace %s {\n", strings.ReplaceAll(c.Namespace, ".", "::"))
		}
		fmt.Fprintf(&b, "class %s {\npublic:\n", sanitizeIdent(c.Name))
		for _, f := range fieldsByClass[k] {
			typ := f.Type
			if typ == "" {
				typ = "void*"
			}
			fmt.Fprintf(&b, "    %s %s; // offset %s%s\n", typ, sanitizeIdent(f.Name), f.Offset, inferredTag(f.Inferred))
		}
		for _, m := range methodsByClass[k] {
			ret := m.ReturnType
			if ret == "" {
				ret = "void"
			}
			fmt.Fprintf(&b, "    %s %s(%s); // RVA %s%s\n", ret, sanitizeIdent(m.Name), m.Parameters, m.RVA, inferredTag(m.Inferred))
		}
		b.WriteString("};\n")
		if c.Namespace != "" {
			b.WriteString("} // namespace " + strings.ReplaceAll(c.Namespace, ".", "::") + "\n")
		}
		b.WriteString("\n")
	}
	if len(freeMethods) > 0 {
		b.WriteString("// Free functions\n")
		sort.Slice(freeMethods, func(i, k int) bool { return freeMethods[i].Name < freeMethods[k].Name })
		for _, m := range freeMethods {
			fmt.Fprintf(&b, "void %s(); // RVA %s%s\n", sanitizeIdent(m.Name), m.RVA, inferredTag(m.Inferred))
		}
	}
	return b.String()
}

func inferredTag(inferred bool) string {
	if inferred {
		return " (inferred)"
	}
	return ""
}

func sanitizeIdent(s string) string {
	if s == "" {
		return "_"
	}
	var b strings.Builder
	for i, r := range s {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' && i > 0 || r == '~' && i == 0 {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

// Export renders the requested scope in the requested format.
// Returns content, file extension and MIME type.
func Export(j *models.Job, format, scope string) ([]byte, string, string, error) {
	switch format {
	case "hpp":
		return []byte(RawDump(j)), "hpp", "text/plain; charset=utf-8", nil
	case "txt":
		return []byte(textExport(j, scope)), "txt", "text/plain; charset=utf-8", nil
	case "json":
		var payload any
		switch scope {
		case "classes":
			payload = j.Classes
		case "methods":
			payload = j.Methods
		case "fields":
			payload = j.Fields
		case "offsets":
			payload = j.Offsets
		default:
			payload = map[string]any{
				"summary": j.Summary, "counts": j.Counts, "classes": j.Classes,
				"methods": j.Methods, "fields": j.Fields, "offsets": j.Offsets,
				"protection": j.Protection, "strings": j.Strings,
			}
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		return data, "json", "application/json", err
	case "csv":
		var buf strings.Builder
		w := csv.NewWriter(&buf)
		writeCSV(w, j, scope)
		w.Flush()
		return []byte(buf.String()), "csv", "text/csv; charset=utf-8", w.Error()
	}
	return nil, "", "", fmt.Errorf("format tidak didukung: %s", format)
}

func textExport(j *models.Job, scope string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Universal Dumper export\nFile: %s\nEngine: %s\nFormat: %s\nArchitecture: %s\nPackage: %s\n\n",
		j.FileName, j.Summary.Engine, j.Summary.BinaryFormat, j.Summary.Architecture, j.Summary.PackageName)
	if scope == "complete" || scope == "classes" {
		fmt.Fprintf(&b, "== Classes (%d) ==\n", len(j.Classes))
		for _, c := range j.Classes {
			fmt.Fprintf(&b, "%s%s (fields=%d methods=%d)\n", nsPrefix(c.Namespace), c.Name, c.FieldCount, c.MethodCount)
		}
		b.WriteString("\n")
	}
	if scope == "complete" || scope == "methods" {
		fmt.Fprintf(&b, "== Methods (%d) ==\n", len(j.Methods))
		for _, m := range j.Methods {
			fmt.Fprintf(&b, "%s%s.%s(%s) -> %s  RVA %s%s\n", nsPrefix(m.Namespace), m.ClassName, m.Name, m.Parameters, m.ReturnType, m.RVA, inferredTag(m.Inferred))
		}
		b.WriteString("\n")
	}
	if scope == "complete" || scope == "fields" {
		fmt.Fprintf(&b, "== Fields (%d) ==\n", len(j.Fields))
		for _, f := range j.Fields {
			fmt.Fprintf(&b, "%s%s.%s : %s  offset %s%s\n", nsPrefix(f.Namespace), f.ClassName, f.Name, f.Type, f.Offset, inferredTag(f.Inferred))
		}
		b.WriteString("\n")
	}
	if scope == "complete" || scope == "offsets" {
		fmt.Fprintf(&b, "== Offsets (%d) ==\n", len(j.Offsets))
		for _, o := range j.Offsets {
			fmt.Fprintf(&b, "%s  %s  %s\n", o.RVA, o.Kind, o.Symbol)
		}
		b.WriteString("\n")
	}
	if scope == "complete" {
		fmt.Fprintf(&b, "== Protection (%d) ==\n", len(j.Protection))
		for _, p := range j.Protection {
			fmt.Fprintf(&b, "[%s] %s (%.0f%%): %s\n", p.Status, p.Type, p.Confidence*100, p.Evidence)
		}
	}
	return b.String()
}

func nsPrefix(ns string) string {
	if ns == "" {
		return ""
	}
	return ns + "."
}

func writeCSV(w *csv.Writer, j *models.Job, scope string) {
	switch scope {
	case "classes":
		_ = w.Write([]string{"name", "namespace", "fieldCount", "methodCount"})
		for _, c := range j.Classes {
			_ = w.Write([]string{c.Name, c.Namespace, fmt.Sprint(c.FieldCount), fmt.Sprint(c.MethodCount)})
		}
	case "fields":
		_ = w.Write([]string{"name", "className", "namespace", "type", "offset", "inferred"})
		for _, f := range j.Fields {
			_ = w.Write([]string{f.Name, f.ClassName, f.Namespace, f.Type, f.Offset, fmt.Sprint(f.Inferred)})
		}
	case "offsets":
		_ = w.Write([]string{"symbol", "className", "methodName", "offset", "rva", "address", "kind"})
		for _, o := range j.Offsets {
			_ = w.Write([]string{o.Symbol, o.ClassName, o.MethodName, o.Offset, o.RVA, o.Address, o.Kind})
		}
	default: // methods + complete (methods are the tabular core)
		_ = w.Write([]string{"name", "className", "namespace", "returnType", "parameters", "offset", "rva", "address", "inferred"})
		for _, m := range j.Methods {
			_ = w.Write([]string{m.Name, m.ClassName, m.Namespace, m.ReturnType, m.Parameters, m.Offset, m.RVA, m.Address, fmt.Sprint(m.Inferred)})
		}
	}
}
