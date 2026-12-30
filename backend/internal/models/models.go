// Package models defines the shared data types exchanged between the
// analysis engines, storage, exporter and HTTP API layers.
package models

import "time"

// Job status values.
const (
	StatusQueued    = "queued"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

// Summary is the high level description of one analysed file.
type Summary struct {
	ApplicationName string   `json:"applicationName"`
	PackageName     string   `json:"packageName"`
	Engine          string   `json:"engine"`
	Architecture    string   `json:"architecture"`
	BinaryFormat    string   `json:"binaryFormat"`
	EntryPoint      string   `json:"entryPoint"`
	ImageBase       string   `json:"imageBase"`
	SectionCount    int      `json:"sectionCount"`
	SymbolCount     int      `json:"symbolCount"`
	StringCount     int      `json:"stringCount"`
	ClassCount      int      `json:"classCount"`
	MethodCount     int      `json:"methodCount"`
	FieldCount      int      `json:"fieldCount"`
	DetectionReport []string `json:"detectionReport"`
}

// Class is one recovered type.
type Class struct {
	Name        string `json:"name"`
	Namespace   string `json:"namespace"`
	FieldCount  int    `json:"fieldCount"`
	MethodCount int    `json:"methodCount"`
}

// Method is one recovered function/method. Offset/RVA/Address are hex
// strings ("0x...") because dump consumers work in hex. Inferred marks
// entries derived from naming patterns rather than explicit metadata.
type Method struct {
	Name       string `json:"name"`
	ClassName  string `json:"className"`
	Namespace  string `json:"namespace"`
	ReturnType string `json:"returnType"`
	Parameters string `json:"parameters"`
	Offset     string `json:"offset"`
	RVA        string `json:"rva"`
	Address    string `json:"address"`
	Inferred   bool   `json:"inferred"`
}

// Field is one recovered field / global object symbol.
type Field struct {
	Name      string `json:"name"`
	ClassName string `json:"className"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	Offset    string `json:"offset"`
	Inferred  bool   `json:"inferred"`
}

// Offset is one addressable symbol.
type Offset struct {
	Symbol     string `json:"symbol"`
	ClassName  string `json:"className"`
	MethodName string `json:"methodName"`
	Offset     string `json:"offset"`
	RVA        string `json:"rva"`
	Address    string `json:"address"`
	Kind       string `json:"kind"` // function | object | export | import | method
}

// ProtectionFinding is one protection-analysis observation. This is
// detection only; the tool never attempts to bypass any protection.
type ProtectionFinding struct {
	Type           string  `json:"type"`
	Status         string  `json:"status"` // detected | not_detected | warning | info | not_applicable
	Evidence       string  `json:"evidence"`
	Confidence     float64 `json:"confidence"` // 0..1
	Recommendation string  `json:"recommendation"`
}

// SectionInfo is kept for the protection analyzer and persistence.
type SectionInfo struct {
	Name    string  `json:"name"`
	Size    uint64  `json:"size"`
	Entropy float64 `json:"entropy"`
}

// Job is the full persisted record of one analysis.
type Job struct {
	ID           string              `json:"id"`
	FileName     string              `json:"fileName"`
	FileSize     int64               `json:"fileSize"`
	AnalysisType string              `json:"analysisType"`
	Status       string              `json:"status"`
	Progress     int                 `json:"progress"`
	Stage        string              `json:"stage"`
	CreatedAt    time.Time           `json:"createdAt"`
	StartedAt    *time.Time          `json:"startedAt,omitempty"`
	FinishedAt   *time.Time          `json:"finishedAt,omitempty"`
	DurationMs   int64               `json:"durationMs"`
	Error        string              `json:"error"`
	Summary      Summary             `json:"summary"`
	Counts       map[string]int      `json:"counts"`
	Classes      []Class             `json:"classes"`
	Methods      []Method            `json:"methods"`
	Fields       []Field             `json:"fields"`
	Offsets      []Offset            `json:"offsets"`
	Protection   []ProtectionFinding `json:"protection"`
	Strings      []string            `json:"strings"`
	Sections     []SectionInfo       `json:"sections"`
	Imports      []string            `json:"imports"`
	Warnings     []string            `json:"warnings"`
	// Internal facts used by the protection analyzer / re-analysis.
	StoredPath      string   `json:"storedPath"`
	HasSymtab       bool     `json:"hasSymtab"`
	IsManaged       bool     `json:"isManaged"`
	MetadataVersion int      `json:"metadataVersion"` // -1 = none found
	MetadataValid   bool     `json:"metadataValid"`
	SymbolNames     []string `json:"symbolNames,omitempty"`
}

// JobSummary is the compact list representation.
type JobSummary struct {
	ID           string    `json:"id"`
	FileName     string    `json:"fileName"`
	FileSize     int64     `json:"fileSize"`
	AnalysisType string    `json:"analysisType"`
	Engine       string    `json:"engine"`
	Status       string    `json:"status"`
	Progress     int       `json:"progress"`
	ClassCount   int       `json:"classCount"`
	MethodCount  int       `json:"methodCount"`
	CreatedAt    time.Time `json:"createdAt"`
	DurationMs   int64     `json:"durationMs"`
}

// Summarize converts a Job to its JobSummary.
func (j *Job) Summarize() JobSummary {
	return JobSummary{
		ID: j.ID, FileName: j.FileName, FileSize: j.FileSize,
		AnalysisType: j.AnalysisType, Engine: j.Summary.Engine,
		Status: j.Status, Progress: j.Progress,
		ClassCount: len(j.Classes), MethodCount: len(j.Methods),
		CreatedAt: j.CreatedAt, DurationMs: j.DurationMs,
	}
}

// JobDetail is the GET /analyze/:id representation.
type JobDetail struct {
	ID           string         `json:"id"`
	FileName     string         `json:"fileName"`
	FileSize     int64          `json:"fileSize"`
	AnalysisType string         `json:"analysisType"`
	Status       string         `json:"status"`
	Progress     int            `json:"progress"`
	Stage        string         `json:"stage"`
	CreatedAt    time.Time      `json:"createdAt"`
	StartedAt    *time.Time     `json:"startedAt,omitempty"`
	FinishedAt   *time.Time     `json:"finishedAt,omitempty"`
	DurationMs   int64          `json:"durationMs"`
	Error        string         `json:"error"`
	Summary      Summary        `json:"summary"`
	Counts       map[string]int `json:"counts"`
}

// Detail converts a Job to its JobDetail.
func (j *Job) Detail() JobDetail {
	return JobDetail{
		ID: j.ID, FileName: j.FileName, FileSize: j.FileSize,
		AnalysisType: j.AnalysisType, Status: j.Status, Progress: j.Progress,
		Stage: j.Stage, CreatedAt: j.CreatedAt, StartedAt: j.StartedAt,
		FinishedAt: j.FinishedAt, DurationMs: j.DurationMs, Error: j.Error,
		Summary: j.Summary, Counts: j.Counts,
	}
}

// Analysis is the partial result produced by one format parser. The
// extractor merges several of these (e.g. the .so + .dex inside an APK).
type Analysis struct {
	Engine          string
	Architecture    string
	BinaryFormat    string
	EntryPoint      uint64
	ImageBase       uint64
	PackageName     string
	ApplicationName string
	SectionCount    int
	SymbolCount     int
	Classes         []Class
	Methods         []Method
	Fields          []Field
	Offsets         []Offset
	Strings         []string
	Sections        []SectionInfo
	Imports         []string
	SymbolNames     []string
	Detection       []string
	Warnings        []string
	HasSymtab       bool
	IsManaged       bool
	MetadataVersion int // -1 = none
	MetadataValid   bool
}

// NewAnalysis returns an Analysis with MetadataVersion unset.
func NewAnalysis() *Analysis { return &Analysis{MetadataVersion: -1} }
