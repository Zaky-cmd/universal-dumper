// Package metadata parses Unity IL2CPP global-metadata.dat headers/string
// heaps, .NET (Mono) metadata string heaps, and Android binary XML string
// pools. Where a full table layout is version-dependent and not
// implemented, it reports that limitation instead of inventing data.
package metadata

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf16"

	binpkg "universal-dumper/internal/analyzer/binary"
	"universal-dumper/internal/models"
)

// IL2CPPMetadataMagic is the sanity value at offset 0 of
// global-metadata.dat (stored little-endian).
const IL2CPPMetadataMagic = 0xFAB11BAF

// ParseIL2CPPMetadata reads the metadata header and string heaps.
//
// The header begins (all int32 LE): sanity, version,
// stringLiteralOffset, stringLiteralSize, stringLiteralDataOffset,
// stringLiteralDataSize, stringOffset, stringSize, ... This prefix is
// stable across metadata versions 16-31. The type/method/field table
// layouts after it changed repeatedly between versions, so this parser
// deliberately does NOT fabricate class/method entries from them; it
// extracts the real strings and reports the limitation.
func ParseIL2CPPMetadata(data []byte) (*models.Analysis, error) {
	if len(data) < 32 {
		return nil, fmt.Errorf("global-metadata.dat terlalu kecil (%d byte)", len(data))
	}
	le := binary.LittleEndian
	a := models.NewAnalysis()
	a.BinaryFormat = "IL2CPP global-metadata.dat"
	a.Engine = "Unity IL2CPP"
	magic := le.Uint32(data[0:])
	version := int32(le.Uint32(data[4:]))
	a.MetadataVersion = int(version)
	if magic != IL2CPPMetadataMagic {
		a.MetadataValid = false
		a.Warnings = append(a.Warnings, fmt.Sprintf("magic metadata tidak cocok: 0x%08X (diharapkan 0x%08X)", magic, IL2CPPMetadataMagic))
		return a, fmt.Errorf("magic global-metadata.dat tidak cocok: 0x%08X", magic)
	}
	a.MetadataValid = true
	a.Detection = append(a.Detection, fmt.Sprintf("global-metadata.dat valid, versi metadata %d", version))
	if version < 16 || version > 31 {
		a.Warnings = append(a.Warnings, fmt.Sprintf("versi metadata %d di luar rentang yang dikenal (16-31); layout tabel mungkin tidak didukung", version))
	}
	strLitOff, strLitSize := int(le.Uint32(data[8:])), int(le.Uint32(data[12:]))
	strLitDataOff, strLitDataSize := int(le.Uint32(data[16:])), int(le.Uint32(data[20:]))
	strOff, strSize := int(le.Uint32(data[24:])), int(le.Uint32(data[28:]))
	a.SectionCount = 3
	a.Sections = append(a.Sections,
		models.SectionInfo{Name: "stringLiteral", Size: uint64(strLitSize)},
		models.SectionInfo{Name: "stringLiteralData", Size: uint64(strLitDataSize)},
		models.SectionInfo{Name: "string", Size: uint64(strSize)},
	)
	// Identifier string heap: NUL-separated UTF-8.
	if strOff > 0 && strOff < len(data) && strSize > 0 {
		end := strOff + strSize
		if end > len(data) {
			end = len(data)
			a.Warnings = append(a.Warnings, "string heap metadata melewati akhir file")
		}
		for _, s := range strings.Split(string(data[strOff:end]), "\x00") {
			if len(s) >= 2 && isPrintable(s) {
				a.Strings = append(a.Strings, s)
			}
			if len(a.Strings) >= 10000 {
				break
			}
		}
	}
	// String literals: entries {length uint32, dataIndex uint32}.
	litCount := 0
	if strLitOff > 0 && strLitSize >= 8 && strLitDataOff > 0 {
		for i := 0; i+8 <= strLitSize; i += 8 {
			off := strLitOff + i
			if off+8 > len(data) {
				break
			}
			length := int(le.Uint32(data[off:]))
			idx := int(le.Uint32(data[off+4:]))
			start := strLitDataOff + idx
			if length <= 0 || length > 4096 || start < 0 || start+length > len(data) {
				continue
			}
			s := string(data[start : start+length])
			if isPrintable(s) && len(a.Strings) < 10000 {
				a.Strings = append(a.Strings, s)
				litCount++
			}
		}
	}
	a.Detection = append(a.Detection,
		fmt.Sprintf("Diekstrak %d string dari heap metadata (%d literal)", len(a.Strings), litCount),
		"Keterbatasan: tabel type/method/field IL2CPP bergantung versi dan tidak diimplementasikan; class/method diambil dari simbol libil2cpp.so bila tersedia, bukan dikarang dari metadata",
	)
	return a, nil
}

func isPrintable(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return len(s) > 0
}

var (
	identRe     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{1,80}$`)
	namespaceRe = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*(\.[A-Z][A-Za-z0-9_]*)+$`)
)

// ParseMonoMetadata extracts the #Strings and #US heaps from a managed
// PE image. Type/method names are inferred only from strongly patterned
// identifiers (dotted PascalCase = type, get_/set_ = accessor) and are
// marked inferred; full ECMA-335 table decoding is not implemented.
func ParseMonoMetadata(data []byte) (*models.Analysis, error) {
	metaOff, metaSize := binpkg.CLRMetadataRange(data)
	if metaOff < 0 {
		return nil, fmt.Errorf("CLR metadata tidak ditemukan (bukan assembly .NET)")
	}
	end := metaOff + metaSize
	if end > len(data) || metaSize <= 0 {
		end = len(data)
	}
	root := data[metaOff:end]
	le := binary.LittleEndian
	a := models.NewAnalysis()
	a.IsManaged = true
	a.Engine = ".NET / Mono"
	if len(root) < 16 || le.Uint32(root[0:]) != 0x424A5342 { // "BSJB"
		a.Warnings = append(a.Warnings, "signature metadata root BSJB tidak ditemukan")
		return a, fmt.Errorf("metadata root .NET tidak valid")
	}
	verLen := int(le.Uint32(root[12:]))
	pos := 16 + verLen
	if pos+4 > len(root) {
		return a, fmt.Errorf("metadata root terpotong")
	}
	version := strings.TrimRight(string(root[16:16+verLen]), "\x00")
	a.Detection = append(a.Detection, "Metadata .NET "+version)
	pos += 2 // flags
	if pos+2 > len(root) {
		return a, fmt.Errorf("metadata root terpotong")
	}
	numStreams := int(le.Uint16(root[pos:]))
	pos += 2
	type stream struct {
		name string
		off  int
		size int
	}
	var streams []stream
	for i := 0; i < numStreams && pos+8 <= len(root); i++ {
		off := int(le.Uint32(root[pos:]))
		size := int(le.Uint32(root[pos+4:]))
		pos += 8
		start := pos
		for pos < len(root) && root[pos] != 0 {
			pos++
		}
		name := string(root[start:pos])
		pos++                    // NUL
		for (pos-start)%4 != 0 { // pad name field to 4-byte boundary
			pos++
		}
		streams = append(streams, stream{name, off, size})
		a.Sections = append(a.Sections, models.SectionInfo{Name: name, Size: uint64(size)})
	}
	a.SectionCount = len(streams)
	for _, st := range streams {
		if st.off < 0 || st.off >= len(root) {
			continue
		}
		heapEnd := st.off + st.size
		if heapEnd > len(root) {
			heapEnd = len(root)
		}
		heap := root[st.off:heapEnd]
		switch st.name {
		case "#Strings":
			for _, s := range strings.Split(string(heap), "\x00") {
				if len(s) >= 2 && isPrintable(s) && len(a.Strings) < 10000 {
					a.Strings = append(a.Strings, s)
				}
			}
		case "#US":
			// User strings: length-prefixed UTF-16LE with trailing flag byte.
			for i := 1; i < len(heap); {
				n, adv := readCompressedUint(heap[i:])
				if adv == 0 || n == 0 {
					break
				}
				i += adv
				if i+int(n) > len(heap) {
					break
				}
				raw := heap[i : i+int(n)]
				i += int(n)
				if len(raw) >= 3 {
					s := decodeUTF16(raw[:len(raw)-1])
					if len(s) >= 2 && isPrintable(s) && len(a.Strings) < 10000 {
						a.Strings = append(a.Strings, s)
					}
				}
			}
		}
	}
	// Patterned inference only, honestly labelled.
	classSeen := map[string]bool{}
	for _, s := range a.Strings {
		if namespaceRe.MatchString(s) && !classSeen[s] && len(a.Classes) < 5000 {
			classSeen[s] = true
			parts := strings.Split(s, ".")
			a.Classes = append(a.Classes, models.Class{
				Name: parts[len(parts)-1], Namespace: strings.Join(parts[:len(parts)-1], "."),
			})
		}
		if (strings.HasPrefix(s, "get_") || strings.HasPrefix(s, "set_")) && identRe.MatchString(s) && len(a.Methods) < 5000 {
			a.Methods = append(a.Methods, models.Method{
				Name: s, Offset: "0x0", RVA: "0x0", Address: "0x0", Inferred: true,
			})
		}
	}
	a.Detection = append(a.Detection,
		fmt.Sprintf("Diekstrak %d string dari heap #Strings/#US", len(a.Strings)),
		"Keterbatasan: tabel ECMA-335 (#~) tidak didekode penuh; class/method Mono hanya inferensi berpola dari string dan ditandai inferred",
	)
	return a, nil
}

func readCompressedUint(b []byte) (uint32, int) {
	if len(b) == 0 {
		return 0, 0
	}
	switch {
	case b[0]&0x80 == 0:
		return uint32(b[0]), 1
	case b[0]&0xC0 == 0x80 && len(b) >= 2:
		return uint32(b[0]&0x3f)<<8 | uint32(b[1]), 2
	case b[0]&0xE0 == 0xC0 && len(b) >= 4:
		return uint32(b[0]&0x1f)<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]), 4
	}
	return 0, 0
}

func decodeUTF16(b []byte) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, binary.LittleEndian.Uint16(b[i:]))
	}
	return string(utf16.Decode(u))
}

var packageRe = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// ParseAXMLStrings extracts the string pool from a binary
// AndroidManifest.xml and guesses the package name from it (the first
// dotted lowercase identifier that is not an Android system string).
// The guess is heuristic and reported as such by the caller.
func ParseAXMLStrings(data []byte) (stringsFound []string, packageName string) {
	le := binary.LittleEndian
	if len(data) < 8 {
		return nil, ""
	}
	// Walk chunks after the file header (type 0x0003).
	pos := 8
	if len(data) >= 8 {
		if hs := int(le.Uint16(data[2:])); hs >= 8 {
			pos = hs
		}
	}
	for pos+8 <= len(data) {
		chunkType := le.Uint16(data[pos:])
		headerSize := int(le.Uint16(data[pos+2:]))
		chunkSize := int(le.Uint32(data[pos+4:]))
		if chunkSize < 8 || pos+chunkSize > len(data)+8 {
			break
		}
		if chunkType == 0x0001 { // RES_STRING_POOL_TYPE
			stringsFound = parseStringPool(data[pos:min(pos+chunkSize, len(data))], headerSize)
			break
		}
		pos += chunkSize
	}
	for _, s := range stringsFound {
		if packageRe.MatchString(s) &&
			!strings.HasPrefix(s, "android.") &&
			!strings.Contains(s, ".permission") &&
			!strings.HasPrefix(s, "com.android") &&
			!strings.HasPrefix(s, "androidx.") {
			packageName = s
			break
		}
	}
	return stringsFound, packageName
}

func parseStringPool(chunk []byte, headerSize int) []string {
	le := binary.LittleEndian
	if len(chunk) < 28 {
		return nil
	}
	stringCount := int(le.Uint32(chunk[8:]))
	flags := le.Uint32(chunk[16:])
	stringsStart := int(le.Uint32(chunk[20:]))
	utf8 := flags&0x100 != 0
	var out []string
	for i := 0; i < stringCount; i++ {
		offPos := headerSize + i*4
		if offPos+4 > len(chunk) {
			break
		}
		off := stringsStart + int(le.Uint32(chunk[offPos:]))
		if off < 0 || off >= len(chunk) {
			continue
		}
		if utf8 {
			// u8/u16 char length, then u8/u16 byte length, then bytes.
			p := off
			_, adv := readAXMLLen8(chunk[p:])
			p += adv
			byteLen, adv2 := readAXMLLen8(chunk[p:])
			p += adv2
			if p+byteLen > len(chunk) {
				continue
			}
			out = append(out, string(chunk[p:p+byteLen]))
		} else {
			if off+2 > len(chunk) {
				continue
			}
			n := int(le.Uint16(chunk[off:]))
			p := off + 2
			if n&0x8000 != 0 {
				if p+2 > len(chunk) {
					continue
				}
				n = (n&0x7fff)<<16 | int(le.Uint16(chunk[p:]))
				p += 2
			}
			if p+n*2 > len(chunk) {
				continue
			}
			out = append(out, decodeUTF16(chunk[p:p+n*2]))
		}
	}
	return out
}

func readAXMLLen8(b []byte) (int, int) {
	if len(b) == 0 {
		return 0, 0
	}
	if b[0]&0x80 != 0 && len(b) >= 2 {
		return int(b[0]&0x7f)<<8 | int(b[1]), 2
	}
	return int(b[0]), 1
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
