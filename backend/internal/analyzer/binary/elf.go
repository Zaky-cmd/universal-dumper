package binary

import (
	"encoding/binary"
	"fmt"
	"strings"

	"universal-dumper/internal/engine/symbols"
	"universal-dumper/internal/models"
)

type elfSection struct {
	Name    string
	Type    uint32
	Flags   uint64
	Addr    uint64
	Offset  uint64
	Size    uint64
	Link    uint32
	EntSize uint64
}

var elfMachines = map[uint16]string{
	0: "None", 3: "x86", 8: "MIPS", 20: "PowerPC", 21: "PowerPC64",
	40: "ARM", 50: "IA-64", 62: "x86_64", 75: "VAX", 88: "Renesas H8",
	164: "Qualcomm DSP6", 165: "8051", 183: "AArch64", 243: "RISC-V",
	247: "BPF", 252: "CSKY",
}

// ParseELF parses a 32/64-bit little- or big-endian ELF image.
func ParseELF(data []byte) (*models.Analysis, error) {
	if len(data) < 16 || data[0] != 0x7f || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
		return nil, fmt.Errorf("bukan file ELF (magic tidak cocok)")
	}
	class := data[4] // 1=32, 2=64
	encoding := data[5]
	var bo binary.ByteOrder = binary.LittleEndian
	endianName := "LE"
	if encoding == 2 {
		bo = binary.BigEndian
		endianName = "BE"
	} else if encoding != 1 {
		return nil, fmt.Errorf("ELF data encoding tidak dikenal: %d", encoding)
	}
	if class != 1 && class != 2 {
		return nil, fmt.Errorf("ELF class tidak dikenal: %d", class)
	}
	is64 := class == 2
	need := 52
	if is64 {
		need = 64
	}
	if len(data) < need {
		return nil, fmt.Errorf("header ELF terpotong (%d byte)", len(data))
	}
	u16 := func(off int) uint16 { return bo.Uint16(data[off:]) }
	u32 := func(off int) uint32 { return bo.Uint32(data[off:]) }
	var entry, phoff, shoff uint64
	var machine, phentsize, phnum, shentsize, shnum, shstrndx uint16
	var eType uint16
	eType = u16(16)
	machine = u16(18)
	if is64 {
		entry = bo.Uint64(data[24:])
		phoff = bo.Uint64(data[32:])
		shoff = bo.Uint64(data[40:])
		phentsize, phnum = u16(54), u16(56)
		shentsize, shnum, shstrndx = u16(58), u16(60), u16(62)
	} else {
		entry = uint64(u32(24))
		phoff = uint64(u32(28))
		shoff = uint64(u32(32))
		phentsize, phnum = u16(42), u16(44)
		shentsize, shnum, shstrndx = u16(46), u16(48), u16(50)
	}

	a := models.NewAnalysis()
	bits := "32"
	if is64 {
		bits = "64"
	}
	a.BinaryFormat = fmt.Sprintf("ELF%s %s", bits, endianName)
	if arch, ok := elfMachines[machine]; ok {
		a.Architecture = arch
	} else {
		a.Architecture = fmt.Sprintf("machine-%d", machine)
	}
	a.EntryPoint = entry
	typeName := map[uint16]string{1: "relocatable", 2: "executable", 3: "shared object", 4: "core"}[eType]
	if typeName != "" {
		a.Detection = append(a.Detection, "ELF "+typeName+" "+a.Architecture)
	}

	foundBase := false
	// Program headers: image base = lowest PT_LOAD vaddr (page aligned).
	if phoff > 0 && phentsize > 0 {
		for i := 0; i < int(phnum); i++ {
			off := phoff + uint64(i)*uint64(phentsize)
			if off+8 > uint64(len(data)) {
				a.Warnings = append(a.Warnings, "program header terpotong")
				break
			}
			pType := bo.Uint32(data[off:])
			var vaddr uint64
			if is64 {
				if off+24 <= uint64(len(data)) {
					vaddr = bo.Uint64(data[off+16:])
				}
			} else if off+12 <= uint64(len(data)) {
				vaddr = uint64(bo.Uint32(data[off+8:]))
			}
			if pType == 1 { // PT_LOAD
				base := vaddr &^ 0xfff
				if !foundBase || base < a.ImageBase {
					a.ImageBase = base
					foundBase = true
				}
			}
		}
	}

	// Section headers.
	var sections []elfSection
	if shoff > 0 && shentsize > 0 && shnum > 0 {
		for i := 0; i < int(shnum); i++ {
			off := shoff + uint64(i)*uint64(shentsize)
			var s elfSection
			var nameOff uint32
			if is64 {
				if off+64 > uint64(len(data)) {
					a.Warnings = append(a.Warnings, "section header terpotong")
					break
				}
				nameOff = bo.Uint32(data[off:])
				s.Type = bo.Uint32(data[off+4:])
				s.Flags = bo.Uint64(data[off+8:])
				s.Addr = bo.Uint64(data[off+16:])
				s.Offset = bo.Uint64(data[off+24:])
				s.Size = bo.Uint64(data[off+32:])
				s.Link = bo.Uint32(data[off+40:])
				s.EntSize = bo.Uint64(data[off+56:])
			} else {
				if off+40 > uint64(len(data)) {
					a.Warnings = append(a.Warnings, "section header terpotong")
					break
				}
				nameOff = bo.Uint32(data[off:])
				s.Type = bo.Uint32(data[off+4:])
				s.Flags = uint64(bo.Uint32(data[off+8:]))
				s.Addr = uint64(bo.Uint32(data[off+12:]))
				s.Offset = uint64(bo.Uint32(data[off+16:]))
				s.Size = uint64(bo.Uint32(data[off+20:]))
				s.Link = bo.Uint32(data[off+24:])
				s.EntSize = uint64(bo.Uint32(data[off+36:]))
			}
			s.Name = fmt.Sprintf("#%d", nameOff) // resolved below
			sections = append(sections, s)
			_ = nameOff
		}
		// Resolve names via shstrtab.
		if int(shstrndx) < len(sections) {
			strSec := sections[shstrndx]
			strData := slice(data, strSec.Offset, strSec.Size)
			for i := range sections {
				// name offset was stashed in the placeholder name
				var noff int
				fmt.Sscanf(sections[i].Name, "#%d", &noff)
				sections[i].Name = cstr(strData, noff)
			}
		}
	}
	a.SectionCount = len(sections)
	for _, s := range sections {
		raw := slice(data, s.Offset, s.Size)
		ent := 0.0
		if s.Type != 8 { // not SHT_NOBITS
			ent = Entropy(raw)
		}
		a.Sections = append(a.Sections, models.SectionInfo{Name: s.Name, Size: s.Size, Entropy: ent})
		if s.Offset+s.Size > uint64(len(data)) && s.Type != 8 && s.Size > 0 {
			a.Warnings = append(a.Warnings, fmt.Sprintf("section %s melewati akhir file", s.Name))
		}
	}

	// Strings from .rodata-like sections (fallback: whole file).
	var strData []byte
	for _, s := range sections {
		if strings.HasPrefix(s.Name, ".rodata") || s.Name == ".comment" {
			strData = append(strData, slice(data, s.Offset, s.Size)...)
			strData = append(strData, 0)
		}
	}
	if len(strData) == 0 {
		strData = data
	}
	a.Strings = ExtractStrings(strData, maxStrings)

	// Symbols from .symtab (2) and .dynsym (11).
	seen := map[string]bool{}
	for _, s := range sections {
		if s.Type != 2 && s.Type != 11 {
			continue
		}
		if s.Type == 2 {
			a.HasSymtab = true
		}
		if int(s.Link) >= len(sections) {
			a.Warnings = append(a.Warnings, fmt.Sprintf("symbol table %s link tidak valid", s.Name))
			continue
		}
		strSec := sections[s.Link]
		strTab := slice(data, strSec.Offset, strSec.Size)
		entSize := s.EntSize
		if entSize == 0 {
			if is64 {
				entSize = 24
			} else {
				entSize = 16
			}
		}
		count := 0
		if entSize > 0 {
			count = int(s.Size / entSize)
		}
		for i := 0; i < count && a.SymbolCount < maxSymbols; i++ {
			off := s.Offset + uint64(i)*entSize
			var nameOff uint32
			var info byte
			var shndx uint16
			var value, size uint64
			if is64 {
				if off+24 > uint64(len(data)) {
					break
				}
				nameOff = bo.Uint32(data[off:])
				info = data[off+4]
				shndx = bo.Uint16(data[off+6:])
				value = bo.Uint64(data[off+8:])
				size = bo.Uint64(data[off+16:])
			} else {
				if off+16 > uint64(len(data)) {
					break
				}
				nameOff = bo.Uint32(data[off:])
				value = uint64(bo.Uint32(data[off+4:]))
				size = uint64(bo.Uint32(data[off+8:]))
				info = data[off+12]
				shndx = bo.Uint16(data[off+14:])
			}
			name := cstr(strTab, int(nameOff))
			if name == "" {
				continue
			}
			// Strip version suffixes like foo@@GLIBC_2.2.5 / foo@...
			if idx := strings.Index(name, "@"); idx > 0 {
				name = name[:idx]
			}
			symType := info & 0x0f
			key := fmt.Sprintf("%s|%d|%d", name, symType, value)
			if seen[key] {
				continue
			}
			seen[key] = true
			a.SymbolCount++
			a.SymbolNames = append(a.SymbolNames, name)
			_ = size
			demangled := symbols.Demangle(name)
			ns, class, method, inferred := symbols.SplitClassMethod(demangled)
			rva := value
			if a.ImageBase != 0 && value >= a.ImageBase {
				rva = value - a.ImageBase
			}
			switch symType {
			case 2: // STT_FUNC
				kind := "function"
				if value == 0 || shndx == 0 { // undefined: imported symbol
					kind = "import"
					a.Imports = append(a.Imports, demangled)
					a.Offsets = append(a.Offsets, models.Offset{
						Symbol: demangled, ClassName: class, MethodName: method,
						Offset: Hex(rva), RVA: Hex(rva), Address: Hex(value), Kind: kind,
					})
					continue
				}
				a.Methods = append(a.Methods, models.Method{
					Name: method, ClassName: class, Namespace: ns,
					ReturnType: "", Parameters: "",
					Offset: Hex(rva), RVA: Hex(rva), Address: Hex(value),
					Inferred: inferred,
				})
				a.Offsets = append(a.Offsets, models.Offset{
					Symbol: demangled, ClassName: class, MethodName: method,
					Offset: Hex(rva), RVA: Hex(rva), Address: Hex(value), Kind: kind,
				})
			case 1: // STT_OBJECT - only class-like names become fields
				if class != "" {
					a.Fields = append(a.Fields, models.Field{
						Name: method, ClassName: class, Namespace: ns,
						Type: "object", Offset: Hex(rva), Inferred: true,
					})
				}
				a.Offsets = append(a.Offsets, models.Offset{
					Symbol: demangled, ClassName: class, MethodName: method,
					Offset: Hex(rva), RVA: Hex(rva), Address: Hex(value), Kind: "object",
				})
			}
		}
	}
	if !a.HasSymtab {
		a.Detection = append(a.Detection, "Tidak ada .symtab (binary stripped); hanya .dynsym yang tersedia")
	}
	if ContainsFold(a.Strings, "il2cpp") || ContainsFold(a.SymbolNames, "il2cpp") {
		a.Engine = "Unity IL2CPP"
		a.Detection = append(a.Detection, "Indikator Unity IL2CPP ditemukan di string/simbol")
	} else if ContainsFold(a.Strings, "unity") {
		a.Engine = "Unity"
		a.Detection = append(a.Detection, "String Unity ditemukan")
	}
	return a, nil
}
