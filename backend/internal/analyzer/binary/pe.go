package binary

import (
	"encoding/binary"
	"fmt"
	"strings"

	"universal-dumper/internal/engine/symbols"
	"universal-dumper/internal/models"
)

type peSection struct {
	Name    string
	VSize   uint32
	VAddr   uint32
	RawSize uint32
	RawPtr  uint32
}

var peMachines = map[uint16]string{
	0x014c: "x86", 0x8664: "x86_64", 0x01c0: "ARM", 0x01c4: "ARMv7",
	0xaa64: "AArch64", 0x0200: "IA-64", 0x5032: "RISC-V32", 0x5064: "RISC-V64",
}

// ParsePE parses a Windows PE (DLL/EXE), including export/import tables
// and CLR (.NET) detection. It also returns the raw CLR metadata location
// through the Analysis (IsManaged) for the Mono engine to inspect.
func ParsePE(data []byte) (*models.Analysis, error) {
	if len(data) < 0x40 || data[0] != 'M' || data[1] != 'Z' {
		return nil, fmt.Errorf("bukan file PE (magic MZ tidak cocok)")
	}
	le := binary.LittleEndian
	peOff := int(le.Uint32(data[0x3c:]))
	if peOff < 0 || peOff+24 > len(data) || string(data[peOff:peOff+4]) != "PE\x00\x00" {
		return nil, fmt.Errorf("header PE tidak ditemukan")
	}
	coff := peOff + 4
	machine := le.Uint16(data[coff:])
	numSections := int(le.Uint16(data[coff+2:]))
	optSize := int(le.Uint16(data[coff+16:]))
	characteristics := le.Uint16(data[coff+18:])
	opt := coff + 20
	if opt+optSize > len(data) || optSize < 96 {
		return nil, fmt.Errorf("optional header PE terpotong")
	}
	magic := le.Uint16(data[opt:])
	is64 := magic == 0x20b
	if magic != 0x10b && !is64 {
		return nil, fmt.Errorf("optional header magic tidak dikenal: 0x%X", magic)
	}
	a := models.NewAnalysis()
	if arch, ok := peMachines[machine]; ok {
		a.Architecture = arch
	} else {
		a.Architecture = fmt.Sprintf("machine-0x%04X", machine)
	}
	if characteristics&0x2000 != 0 {
		a.BinaryFormat = "PE DLL"
	} else {
		a.BinaryFormat = "PE EXE"
	}
	if is64 {
		a.BinaryFormat += " (PE32+)"
	} else {
		a.BinaryFormat += " (PE32)"
	}
	a.EntryPoint = uint64(le.Uint32(data[opt+16:]))
	if is64 {
		a.ImageBase = le.Uint64(data[opt+24:])
	} else {
		a.ImageBase = uint64(le.Uint32(data[opt+28:]))
	}
	// Data directories.
	dirBase := opt + 96
	if is64 {
		dirBase = opt + 112
	}
	numDirs := 0
	if dirBase-4 >= opt {
		numDirs = int(le.Uint32(data[dirBase-4:]))
	}
	dir := func(i int) (uint32, uint32) {
		if i >= numDirs || dirBase+i*8+8 > opt+optSize {
			return 0, 0
		}
		return le.Uint32(data[dirBase+i*8:]), le.Uint32(data[dirBase+i*8+4:])
	}

	// Sections.
	secOff := opt + optSize
	var sections []peSection
	for i := 0; i < numSections; i++ {
		off := secOff + i*40
		if off+40 > len(data) {
			a.Warnings = append(a.Warnings, "section header PE terpotong")
			break
		}
		name := strings.TrimRight(string(data[off:off+8]), "\x00")
		s := peSection{
			Name: name, VSize: le.Uint32(data[off+8:]), VAddr: le.Uint32(data[off+12:]),
			RawSize: le.Uint32(data[off+16:]), RawPtr: le.Uint32(data[off+20:]),
		}
		sections = append(sections, s)
		raw := slice(data, uint64(s.RawPtr), uint64(s.RawSize))
		a.Sections = append(a.Sections, models.SectionInfo{Name: name, Size: uint64(s.RawSize), Entropy: Entropy(raw)})
		if uint64(s.RawPtr)+uint64(s.RawSize) > uint64(len(data)) && s.RawSize > 0 {
			a.Warnings = append(a.Warnings, fmt.Sprintf("section %s melewati akhir file", name))
		}
	}
	a.SectionCount = len(sections)

	rvaToOff := func(rva uint32) int {
		for _, s := range sections {
			size := s.VSize
			if size < s.RawSize {
				size = s.RawSize
			}
			if rva >= s.VAddr && rva < s.VAddr+size {
				return int(s.RawPtr + (rva - s.VAddr))
			}
		}
		if int(rva) < len(data) { // headers mapped 1:1
			return int(rva)
		}
		return -1
	}

	// Strings from .rdata (fallback: whole file).
	var strData []byte
	for _, s := range sections {
		if s.Name == ".rdata" || s.Name == ".text" && len(sections) == 1 {
			strData = append(strData, slice(data, uint64(s.RawPtr), uint64(s.RawSize))...)
			strData = append(strData, 0)
		}
	}
	if len(strData) == 0 {
		strData = data
	}
	a.Strings = ExtractStrings(strData, maxStrings)

	// Export table.
	if expRVA, _ := dir(0); expRVA != 0 {
		if off := rvaToOff(expRVA); off >= 0 && off+40 <= len(data) {
			numFuncs := le.Uint32(data[off+20:])
			numNames := le.Uint32(data[off+24:])
			addrFuncs := le.Uint32(data[off+28:])
			addrNames := le.Uint32(data[off+32:])
			addrOrds := le.Uint32(data[off+36:])
			if dllNameOff := rvaToOff(le.Uint32(data[off+12:])); dllNameOff >= 0 {
				if n := cstr(data, dllNameOff); n != "" {
					a.Detection = append(a.Detection, "Export DLL name: "+n)
				}
			}
			funcsOff, namesOff, ordsOff := rvaToOff(addrFuncs), rvaToOff(addrNames), rvaToOff(addrOrds)
			for i := uint32(0); i < numNames && i < maxSymbols; i++ {
				if namesOff < 0 || ordsOff < 0 || funcsOff < 0 {
					break
				}
				no := namesOff + int(i)*4
				oo := ordsOff + int(i)*2
				if no+4 > len(data) || oo+2 > len(data) {
					break
				}
				nameOff := rvaToOff(le.Uint32(data[no:]))
				ord := le.Uint16(data[oo:])
				if uint32(ord) >= numFuncs {
					continue
				}
				fo := funcsOff + int(ord)*4
				if fo+4 > len(data) || nameOff < 0 {
					continue
				}
				rva := le.Uint32(data[fo:])
				name := cstr(data, nameOff)
				if name == "" {
					continue
				}
				a.SymbolCount++
				a.SymbolNames = append(a.SymbolNames, name)
				demangled := symbols.Demangle(name)
				ns, class, method, inferred := symbols.SplitClassMethod(demangled)
				a.Methods = append(a.Methods, models.Method{
					Name: method, ClassName: class, Namespace: ns,
					Offset: Hex(uint64(rva)), RVA: Hex(uint64(rva)),
					Address: Hex(a.ImageBase + uint64(rva)), Inferred: inferred,
				})
				a.Offsets = append(a.Offsets, models.Offset{
					Symbol: demangled, ClassName: class, MethodName: method,
					Offset: Hex(uint64(rva)), RVA: Hex(uint64(rva)),
					Address: Hex(a.ImageBase + uint64(rva)), Kind: "export",
				})
			}
		}
	}

	// Import table.
	if impRVA, _ := dir(1); impRVA != 0 {
		off := rvaToOff(impRVA)
		for d := 0; off >= 0 && d < 512; d++ {
			desc := off + d*20
			if desc+20 > len(data) {
				break
			}
			origThunk := le.Uint32(data[desc:])
			nameRVA := le.Uint32(data[desc+12:])
			firstThunk := le.Uint32(data[desc+16:])
			if origThunk == 0 && nameRVA == 0 && firstThunk == 0 {
				break
			}
			dllName := ""
			if no := rvaToOff(nameRVA); no >= 0 {
				dllName = cstr(data, no)
			}
			if dllName != "" {
				a.Imports = append(a.Imports, dllName)
			}
			thunkRVA := origThunk
			if thunkRVA == 0 {
				thunkRVA = firstThunk
			}
			to := rvaToOff(thunkRVA)
			entrySize := 4
			ordFlag := uint64(0x80000000)
			if is64 {
				entrySize = 8
				ordFlag = 0x8000000000000000
			}
			for i := 0; to >= 0 && i < 10000; i++ {
				eo := to + i*entrySize
				if eo+entrySize > len(data) {
					break
				}
				var val uint64
				if is64 {
					val = le.Uint64(data[eo:])
				} else {
					val = uint64(le.Uint32(data[eo:]))
				}
				if val == 0 {
					break
				}
				var fname string
				if val&ordFlag != 0 {
					fname = fmt.Sprintf("ordinal_%d", val&0xffff)
				} else if hn := rvaToOff(uint32(val & 0x7fffffff)); hn >= 0 && hn+2 <= len(data) {
					fname = cstr(data, hn+2) // skip hint
				}
				if fname == "" {
					continue
				}
				full := fname
				if dllName != "" {
					full = dllName + "!" + fname
				}
				a.Imports = append(a.Imports, full)
				a.SymbolNames = append(a.SymbolNames, fname)
				ns, class, method, inferred := symbols.SplitClassMethod(symbols.Demangle(fname))
				a.Offsets = append(a.Offsets, models.Offset{
					Symbol: full, ClassName: class, MethodName: method,
					Offset: "0x0", RVA: "0x0", Address: "0x0", Kind: "import",
				})
				_ = ns
				_ = inferred
			}
		}
	}

	// CLR header (directory 14) => managed .NET / Mono assembly.
	if clrRVA, clrSize := dir(14); clrRVA != 0 && clrSize > 0 {
		a.IsManaged = true
		a.Engine = ".NET / Mono"
		a.Detection = append(a.Detection, "CLR header ditemukan: assembly .NET terkelola (Mono/Unity managed atau .NET biasa)")
	}
	if ContainsFold(a.Strings, "il2cpp") {
		a.Engine = "Unity IL2CPP"
		a.Detection = append(a.Detection, "Indikator IL2CPP ditemukan di string")
	} else if a.Engine == "" && ContainsFold(a.Strings, "unity") {
		a.Engine = "Unity"
		a.Detection = append(a.Detection, "String Unity ditemukan")
	}
	return a, nil
}

// CLRMetadataRange returns the file offset/size of the .NET metadata root
// inside a PE image, or -1 when the image is not managed.
func CLRMetadataRange(data []byte) (int, int) {
	if len(data) < 0x40 || data[0] != 'M' || data[1] != 'Z' {
		return -1, 0
	}
	le := binary.LittleEndian
	peOff := int(le.Uint32(data[0x3c:]))
	if peOff < 0 || peOff+24 > len(data) || string(data[peOff:peOff+4]) != "PE\x00\x00" {
		return -1, 0
	}
	coff := peOff + 4
	numSections := int(le.Uint16(data[coff+2:]))
	optSize := int(le.Uint16(data[coff+16:]))
	opt := coff + 20
	if opt+optSize > len(data) || optSize < 96 {
		return -1, 0
	}
	is64 := le.Uint16(data[opt:]) == 0x20b
	dirBase := opt + 96
	if is64 {
		dirBase = opt + 112
	}
	if dirBase+14*8+8 > opt+optSize {
		return -1, 0
	}
	clrRVA := le.Uint32(data[dirBase+14*8:])
	if clrRVA == 0 {
		return -1, 0
	}
	secOff := opt + optSize
	rvaToOff := func(rva uint32) int {
		for i := 0; i < numSections; i++ {
			off := secOff + i*40
			if off+40 > len(data) {
				break
			}
			vsize := le.Uint32(data[off+8:])
			vaddr := le.Uint32(data[off+12:])
			rawSize := le.Uint32(data[off+16:])
			rawPtr := le.Uint32(data[off+20:])
			size := vsize
			if size < rawSize {
				size = rawSize
			}
			if rva >= vaddr && rva < vaddr+size {
				return int(rawPtr + (rva - vaddr))
			}
		}
		return -1
	}
	clrOff := rvaToOff(clrRVA)
	if clrOff < 0 || clrOff+16 > len(data) {
		return -1, 0
	}
	// IMAGE_COR20_HEADER: cb(4) major(2) minor(2) MetaData RVA(4) size(4)
	metaRVA := le.Uint32(data[clrOff+8:])
	metaSize := le.Uint32(data[clrOff+12:])
	metaOff := rvaToOff(metaRVA)
	if metaOff < 0 {
		return -1, 0
	}
	return metaOff, int(metaSize)
}
