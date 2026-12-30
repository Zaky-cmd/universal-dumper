package binary

import (
	"encoding/binary"
	"fmt"
	"strings"

	"universal-dumper/internal/models"
)

// ParseDEX parses an Android DEX file: string/type/proto/field/method id
// tables and class_defs (including class_data for defined members and
// code offsets). All names come from the real DEX tables.
func ParseDEX(data []byte) (*models.Analysis, error) {
	if len(data) < 112 || string(data[0:4]) != "dex\n" {
		return nil, fmt.Errorf("bukan file DEX (magic tidak cocok)")
	}
	le := binary.LittleEndian
	version := strings.TrimRight(string(data[4:8]), "\x00")
	a := models.NewAnalysis()
	a.BinaryFormat = "DEX " + version
	a.Architecture = "Dalvik/ART bytecode"
	a.Engine = "Android DEX"
	a.Detection = append(a.Detection, "DEX versi "+version)

	u32 := func(off int) uint32 {
		if off < 0 || off+4 > len(data) {
			return 0
		}
		return le.Uint32(data[off:])
	}
	stringIDsSize, stringIDsOff := int(u32(56)), int(u32(60))
	typeIDsSize, typeIDsOff := int(u32(64)), int(u32(68))
	protoIDsSize, protoIDsOff := int(u32(72)), int(u32(76))
	fieldIDsSize, fieldIDsOff := int(u32(80)), int(u32(84))
	methodIDsSize, methodIDsOff := int(u32(88)), int(u32(92))
	classDefsSize, classDefsOff := int(u32(96)), int(u32(100))
	a.SectionCount = 6
	for _, s := range []struct {
		name string
		size int
	}{
		{"string_ids", stringIDsSize}, {"type_ids", typeIDsSize}, {"proto_ids", protoIDsSize},
		{"field_ids", fieldIDsSize}, {"method_ids", methodIDsSize}, {"class_defs", classDefsSize},
	} {
		a.Sections = append(a.Sections, models.SectionInfo{Name: s.name, Size: uint64(s.size)})
	}

	// Strings.
	strs := make([]string, 0, stringIDsSize)
	for i := 0; i < stringIDsSize; i++ {
		off := int(u32(stringIDsOff + i*4))
		strs = append(strs, readDEXString(data, off))
	}
	strAt := func(idx int) string {
		if idx < 0 || idx >= len(strs) {
			return ""
		}
		return strs[idx]
	}
	a.Strings = strs
	if len(a.Strings) > maxStrings {
		a.Strings = a.Strings[:maxStrings]
		a.Detection = append(a.Detection, fmt.Sprintf("String DEX dibatasi %d dari %d", maxStrings, len(strs)))
	}

	// Types: descriptor like Lcom/example/Foo; or primitive letter.
	types := make([]string, 0, typeIDsSize)
	for i := 0; i < typeIDsSize; i++ {
		types = append(types, strAt(int(u32(typeIDsOff+i*4))))
	}
	typeAt := func(idx int) string {
		if idx < 0 || idx >= len(types) {
			return ""
		}
		return types[idx]
	}

	// Protos.
	type proto struct{ ret, params string }
	protos := make([]proto, 0, protoIDsSize)
	for i := 0; i < protoIDsSize; i++ {
		off := protoIDsOff + i*12
		retIdx := int(u32(off + 4))
		paramsOff := int(u32(off + 8))
		var params []string
		if paramsOff > 0 && paramsOff+4 <= len(data) {
			n := int(u32(paramsOff))
			for j := 0; j < n && j < 64; j++ {
				po := paramsOff + 4 + j*2
				if po+2 > len(data) {
					break
				}
				params = append(params, prettyType(typeAt(int(le.Uint16(data[po:])))))
			}
		}
		protos = append(protos, proto{ret: prettyType(typeAt(retIdx)), params: strings.Join(params, ", ")})
	}

	// class_data: defined fields/methods + code offsets per class.
	type memberInfo struct{ codeOff uint32 }
	definedMethods := map[string]memberInfo{} // classDesc|name|protoIdx
	definedFields := map[string]bool{}
	classCounts := map[string][2]int{} // descriptor -> {fields, methods}
	for i := 0; i < classDefsSize; i++ {
		off := classDefsOff + i*32
		classIdx := int(u32(off))
		desc := typeAt(classIdx)
		classDataOff := int(u32(off + 24))
		if desc == "" {
			continue
		}
		ns, name := splitDescriptor(desc)
		a.Classes = append(a.Classes, models.Class{Name: name, Namespace: ns})
		if classDataOff <= 0 || classDataOff >= len(data) {
			continue
		}
		r := &ulebReader{data: data, pos: classDataOff}
		staticFields := int(r.next())
		instanceFields := int(r.next())
		directMethods := int(r.next())
		virtualMethods := int(r.next())
		classCounts[desc] = [2]int{staticFields + instanceFields, directMethods + virtualMethods}
		readFields := func(n int) {
			idx := 0
			for j := 0; j < n; j++ {
				idx += int(r.next())
				_ = r.next() // access flags
				if idx < fieldIDsSize {
					definedFields[fmt.Sprintf("%d", idx)] = true
				}
			}
		}
		readFields(staticFields)
		readFields(instanceFields)
		readMethods := func(n int) {
			idx := 0
			for j := 0; j < n; j++ {
				idx += int(r.next())
				_ = r.next() // access flags
				codeOff := r.next()
				definedMethods[fmt.Sprintf("%d", idx)] = memberInfo{codeOff: codeOff}
			}
		}
		readMethods(directMethods)
		readMethods(virtualMethods)
	}
	// Apply defined-member counts.
	for i := range a.Classes {
		// reconstruct descriptor to look up counts
		for desc, c := range classCounts {
			ns, name := splitDescriptor(desc)
			if ns == a.Classes[i].Namespace && name == a.Classes[i].Name {
				a.Classes[i].FieldCount = c[0]
				a.Classes[i].MethodCount = c[1]
				break
			}
		}
	}

	// Fields (all field_ids; defined ones are real members, the rest are
	// references - both are genuine table entries).
	for i := 0; i < fieldIDsSize; i++ {
		off := fieldIDsOff + i*8
		if off+8 > len(data) {
			break
		}
		classIdx := int(le.Uint16(data[off:]))
		typeIdx := int(le.Uint16(data[off+2:]))
		nameIdx := int(u32(off + 4))
		ns, class := splitDescriptor(typeAt(classIdx))
		a.Fields = append(a.Fields, models.Field{
			Name: strAt(nameIdx), ClassName: class, Namespace: ns,
			Type: prettyType(typeAt(typeIdx)), Offset: "0x0",
			Inferred: !definedFields[fmt.Sprintf("%d", i)],
		})
	}

	// Methods (all method_ids with code offset when defined locally).
	for i := 0; i < methodIDsSize; i++ {
		off := methodIDsOff + i*8
		if off+8 > len(data) {
			break
		}
		classIdx := int(le.Uint16(data[off:]))
		protoIdx := int(le.Uint16(data[off+2:]))
		nameIdx := int(u32(off + 4))
		ns, class := splitDescriptor(typeAt(classIdx))
		name := strAt(nameIdx)
		ret, params := "", ""
		if protoIdx < len(protos) {
			ret, params = protos[protoIdx].ret, protos[protoIdx].params
		}
		codeOff := uint32(0)
		defined := false
		if mi, ok := definedMethods[fmt.Sprintf("%d", i)]; ok {
			codeOff, defined = mi.codeOff, true
		}
		a.Methods = append(a.Methods, models.Method{
			Name: name, ClassName: class, Namespace: ns,
			ReturnType: ret, Parameters: params,
			Offset: Hex(uint64(codeOff)), RVA: Hex(uint64(codeOff)), Address: Hex(uint64(codeOff)),
			Inferred: !defined,
		})
		if defined && codeOff != 0 {
			a.Offsets = append(a.Offsets, models.Offset{
				Symbol: class + "." + name, ClassName: class, MethodName: name,
				Offset: Hex(uint64(codeOff)), RVA: Hex(uint64(codeOff)), Address: Hex(uint64(codeOff)),
				Kind: "method",
			})
		}
	}
	a.SymbolCount = methodIDsSize + fieldIDsSize
	if ContainsFold(strs, "unity") || ContainsFold(strs, "il2cpp") {
		a.Detection = append(a.Detection, "Referensi Unity ditemukan di string DEX")
	}
	return a, nil
}

func readDEXString(data []byte, off int) string {
	if off < 0 || off >= len(data) {
		return ""
	}
	r := &ulebReader{data: data, pos: off}
	_ = r.next() // utf16 length
	start := r.pos
	end := start
	for end < len(data) && data[end] != 0 {
		end++
	}
	return string(data[start:end])
}

type ulebReader struct {
	data []byte
	pos  int
}

func (r *ulebReader) next() uint32 {
	var result uint32
	shift := uint(0)
	for r.pos < len(r.data) && shift < 35 {
		b := r.data[r.pos]
		r.pos++
		result |= uint32(b&0x7f) << shift
		if b&0x80 == 0 {
			break
		}
		shift += 7
	}
	return result
}

// splitDescriptor turns Lcom/example/Foo$Inner; into ("com.example","Foo$Inner").
func splitDescriptor(desc string) (string, string) {
	if strings.HasPrefix(desc, "L") && strings.HasSuffix(desc, ";") {
		inner := desc[1 : len(desc)-1]
		if i := strings.LastIndex(inner, "/"); i >= 0 {
			return strings.ReplaceAll(inner[:i], "/", "."), inner[i+1:]
		}
		return "", inner
	}
	return "", prettyType(desc)
}

var primitiveTypes = map[string]string{
	"V": "void", "Z": "boolean", "B": "byte", "C": "char", "S": "short",
	"I": "int", "J": "long", "F": "float", "D": "double",
}

func prettyType(desc string) string {
	if desc == "" {
		return ""
	}
	if strings.HasPrefix(desc, "[") {
		return prettyType(desc[1:]) + "[]"
	}
	if p, ok := primitiveTypes[desc]; ok {
		return p
	}
	ns, name := splitDescriptor(desc)
	if ns != "" {
		return ns + "." + name
	}
	return name
}
