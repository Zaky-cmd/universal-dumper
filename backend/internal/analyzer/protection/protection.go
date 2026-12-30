// Package protection performs detection-only protection analysis:
// obfuscation, packing, stripping, metadata integrity, anti-debugging
// indicators and structural anomalies. It never attempts to bypass
// anti-cheat, DRM, authentication or any other protection.
package protection

import (
	"fmt"
	"regexp"
	"strings"

	"universal-dumper/internal/models"
)

var antiDebugNeedles = []string{
	"ptrace", "tracerpid", "isdebuggerpresent", "checkremotedebuggerpresent",
	"ntqueryinformationprocess", "debugger", "/proc/self/status",
	"frida", "xposed", "substrate", "magisk", "gum-js-loop",
}

var packerSections = []string{"upx", ".packed", "aspack", "themida", "vmprotect", ".vmp", "enigma", "mpress", ".petite"}

var randomNameRe = regexp.MustCompile(`^[a-zA-Z]{1,2}$|^[a-fA-F0-9]{8,}$|^[a-z]{6,}$`)

// Analyze produces findings from the merged analysis facts.
func Analyze(j *models.Job) []models.ProtectionFinding {
	var out []models.ProtectionFinding
	add := func(typ, status, evidence string, conf float64, rec string) {
		out = append(out, models.ProtectionFinding{
			Type: typ, Status: status, Evidence: evidence,
			Confidence: conf, Recommendation: rec,
		})
	}

	// Symbol stripping.
	switch {
	case strings.HasPrefix(j.Summary.BinaryFormat, "ELF") || strings.Contains(j.Summary.BinaryFormat, "APK"):
		if j.HasSymtab {
			add("symbol_stripping", "not_detected", ".symtab tersedia; simbol lokal masih ada", 0.95,
				"Strip binary rilis (strip --strip-all) bila simbol tidak boleh terekspos")
		} else {
			add("symbol_stripping", "detected", "Tidak ada .symtab; hanya simbol dinamis yang tersisa", 0.95,
				"Pertahankan stripping pada build rilis")
		}
	default:
		add("symbol_stripping", "not_applicable", "Format "+j.Summary.BinaryFormat+" tidak memakai .symtab ELF", 0.8,
			"Tidak ada tindakan")
	}

	// Packing: high-entropy sections or known packer section names.
	maxEnt, maxName := 0.0, ""
	packerName := ""
	for _, s := range j.Sections {
		if s.Entropy > maxEnt && s.Size > 512 {
			maxEnt, maxName = s.Entropy, s.Name
		}
		low := strings.ToLower(s.Name)
		for _, p := range packerSections {
			if strings.Contains(low, p) {
				packerName = s.Name
			}
		}
	}
	switch {
	case packerName != "":
		add("packing", "detected", fmt.Sprintf("Nama section khas packer: %s", packerName), 0.9,
			"Verifikasi packer yang dipakai dan dampaknya ke kompatibilitas/antivirus")
	case maxEnt > 7.2:
		add("packing", "warning", fmt.Sprintf("Section %s entropi %.2f bit/byte (>7.2): terkompresi/terenkripsi atau data padat", maxName, maxEnt), 0.7,
			"Periksa apakah section berisi data terkompresi/terenkripsi yang sah")
	default:
		add("packing", "not_detected", fmt.Sprintf("Entropi section maksimum %.2f bit/byte; tidak ada nama section packer", maxEnt), 0.8,
			"Tidak ada tindakan")
	}

	// Obfuscation: many short/random-looking symbol names.
	if len(j.SymbolNames) >= 10 {
		random := 0
		totalLen := 0
		for _, n := range j.SymbolNames {
			totalLen += len(n)
			if randomNameRe.MatchString(n) {
				random++
			}
		}
		ratio := float64(random) / float64(len(j.SymbolNames))
		avg := float64(totalLen) / float64(len(j.SymbolNames))
		if ratio > 0.4 {
			add("obfuscation", "detected",
				fmt.Sprintf("%.0f%% dari %d nama simbol pendek/acak (rata-rata %.1f karakter)", ratio*100, len(j.SymbolNames), avg),
				0.75, "Nama simbol tampak diobfuskasi; pastikan mapping file disimpan aman untuk debugging")
		} else {
			add("obfuscation", "not_detected",
				fmt.Sprintf("Hanya %.0f%% nama simbol pendek/acak dari %d simbol (rata-rata %.1f karakter)", ratio*100, len(j.SymbolNames), avg),
				0.75, "Pertimbangkan obfuscation nama bila logika sensitif terekspos")
		}
	} else {
		add("obfuscation", "info", fmt.Sprintf("Simbol terlalu sedikit (%d) untuk menilai obfuscation nama", len(j.SymbolNames)), 0.5,
			"Tidak ada tindakan")
	}

	// Anti-debugging / instrumentation indicators (detection only).
	var hits []string
	seen := map[string]bool{}
	for _, s := range j.Strings {
		low := strings.ToLower(s)
		for _, n := range antiDebugNeedles {
			if strings.Contains(low, n) && !seen[n] {
				seen[n] = true
				hits = append(hits, n)
			}
		}
	}
	if len(hits) > 0 {
		add("anti_debugging_indicators", "detected",
			"String indikator ditemukan: "+strings.Join(hits, ", ")+" (deteksi saja, tanpa bypass)",
			0.7, "Pastikan pemeriksaan anti-debug tidak mengganggu pengguna sah dan terdokumentasi")
	} else {
		add("anti_debugging_indicators", "not_detected",
			"Tidak ada string indikator anti-debugging/instrumentasi yang dikenal", 0.7,
			"Tidak ada tindakan")
	}

	// Metadata integrity / unsupported format.
	switch {
	case j.MetadataVersion >= 0 && j.MetadataValid:
		add("metadata_integrity", "info",
			fmt.Sprintf("global-metadata.dat magic valid, versi %d", j.MetadataVersion), 0.95,
			"Tidak ada tindakan")
		if j.MetadataVersion < 16 || j.MetadataVersion > 31 {
			add("unsupported_metadata_format", "warning",
				fmt.Sprintf("Versi metadata %d di luar rentang dikenal 16-31; tabel tidak didekode", j.MetadataVersion), 0.9,
				"Gunakan versi Unity yang metadata-nya didukung alat analisis Anda")
		} else {
			add("unsupported_metadata_format", "not_detected",
				"Versi metadata dalam rentang dikenal; tabel type/method tetap tidak didekode oleh alat ini", 0.9,
				"Tidak ada tindakan")
		}
	case j.MetadataVersion >= 0 && !j.MetadataValid:
		add("metadata_integrity", "warning",
			"File metadata ditemukan tetapi magic tidak cocok: rusak atau terenkripsi/terobfuskasi", 0.9,
			"Verifikasi integritas file metadata dari build resmi")
	default:
		add("metadata_integrity", "not_applicable", "Tidak ada global-metadata.dat pada target", 0.8,
			"Tidak ada tindakan")
	}

	// Structural anomalies from parser warnings.
	if len(j.Warnings) > 0 {
		add("structural_anomalies", "warning", strings.Join(j.Warnings, "; "), 0.85,
			"Periksa apakah anomali berasal dari packing/proteksi atau file rusak")
	} else {
		add("structural_anomalies", "not_detected", "Struktur file konsisten dengan formatnya", 0.85,
			"Tidak ada tindakan")
	}

	// Managed code exposure.
	if j.IsManaged {
		add("managed_code_exposure", "info",
			"Assembly .NET terkelola: nama type/method mudah dipulihkan dari metadata", 0.9,
			"Pertimbangkan IL2CPP atau obfuscator .NET untuk rilis bila perlu")
	}
	return out
}
