// Package handlers implements the REST API.
package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"universal-dumper/internal/exporter"
	"universal-dumper/internal/extractor"
	"universal-dumper/internal/models"
	"universal-dumper/internal/storage"
)

// Server bundles dependencies for the HTTP handlers.
type Server struct {
	Manager     *Manager
	Store       *storage.Store
	MaxUploadMB int64
}

var validAnalysisTypes = map[string]bool{
	"auto": true, "il2cpp": true, "mono": true, "non-unity": true, "protection": true,
	"unity-il2cpp": true, "unity-mono": true,
}

// extension -> required magic kind
var extKind = map[string]string{
	".apk": "apk", ".so": "elf", ".elf": "elf", ".dex": "dex",
	".dll": "pe", ".exe": "pe", ".dat": "il2cpp-metadata",
}

// Routes registers all endpoints on a mux (Go 1.22+ patterns).
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("POST /api/v1/upload", s.upload)
	mux.HandleFunc("POST /api/v1/analyze", s.reanalyze)
	mux.HandleFunc("GET /api/v1/analyze/{id}", s.detail)
	mux.HandleFunc("GET /api/v1/analyze/{id}/progress", s.progressSSE)
	mux.HandleFunc("POST /api/v1/analyze/{id}/cancel", s.cancel)
	mux.HandleFunc("GET /api/v1/analyze/{id}/classes", s.classes)
	mux.HandleFunc("GET /api/v1/analyze/{id}/methods", s.methods)
	mux.HandleFunc("GET /api/v1/analyze/{id}/fields", s.fields)
	mux.HandleFunc("GET /api/v1/analyze/{id}/offsets", s.offsets)
	mux.HandleFunc("GET /api/v1/analyze/{id}/protection", s.protection)
	mux.HandleFunc("GET /api/v1/analyze/{id}/raw", s.raw)
	mux.HandleFunc("GET /api/v1/analyze/{id}/export", s.export)
	mux.HandleFunc("DELETE /api/v1/analyze/{id}", s.deleteJob)
	mux.HandleFunc("GET /api/v1/history", s.history)
	mux.HandleFunc("GET /api/v1/stats", s.stats)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "universal-dumper"})
}

var unsafeNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// sanitizeFileName strips directories and unsafe characters (anti
// path-traversal: the result can never contain a separator or "..").
func sanitizeFileName(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	base = unsafeNameChars.ReplaceAllString(base, "_")
	base = strings.Trim(base, ".")
	if base == "" || base == "." || base == ".." {
		base = "upload.bin"
	}
	return base
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	maxBytes := s.MaxUploadMB << 20
	// Total request cap: up to 8 files at the per-file limit.
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes*8+(1<<20))
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "multipart tidak valid atau melebihi batas ukuran: "+err.Error())
		return
	}
	analysisType := r.FormValue("analysisType")
	if analysisType == "" {
		analysisType = "auto"
	}
	if !validAnalysisTypes[analysisType] {
		writeError(w, http.StatusBadRequest, "analysisType tidak valid: "+analysisType)
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, `field multipart "files" wajib diisi`)
		return
	}
	type pending struct {
		name string
		data []byte
	}
	var pend []pending
	for _, fh := range files {
		name := sanitizeFileName(fh.Filename)
		ext := strings.ToLower(filepath.Ext(name))
		wantKind, ok := extKind[ext]
		if !ok {
			writeError(w, http.StatusBadRequest,
				fmt.Sprintf("ekstensi tidak didukung: %s (izinkan APK/SO/ELF/DEX/DLL/EXE/DAT)", fh.Filename))
			return
		}
		if fh.Size > maxBytes {
			writeError(w, http.StatusRequestEntityTooLarge,
				fmt.Sprintf("file %s melebihi batas %d MB", fh.Filename, s.MaxUploadMB))
			return
		}
		f, err := fh.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "gagal membaca upload "+fh.Filename)
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
		f.Close()
		if err != nil || int64(len(data)) > maxBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "file "+fh.Filename+" melebihi batas ukuran")
			return
		}
		if kind := extractor.DetectKind(data); kind != wantKind {
			writeError(w, http.StatusBadRequest,
				fmt.Sprintf("magic bytes %s tidak cocok untuk ekstensi %s (terdeteksi: %s)", fh.Filename, ext, kind))
			return
		}
		pend = append(pend, pending{name, data})
	}
	var summaries []models.JobSummary
	for _, p := range pend {
		id := NewID()
		dir, err := s.Store.JobUploadDir(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "gagal membuat direktori upload")
			return
		}
		stored := filepath.Join(dir, p.name)
		// Defence in depth: stored path must stay inside the job dir.
		if !strings.HasPrefix(stored, filepath.Clean(dir)+string(os.PathSeparator)) {
			writeError(w, http.StatusBadRequest, "nama file tidak aman")
			return
		}
		if err := os.WriteFile(stored, p.data, 0o644); err != nil {
			writeError(w, http.StatusInternalServerError, "gagal menyimpan upload")
			return
		}
		job := &models.Job{
			ID: id, FileName: p.name, FileSize: int64(len(p.data)),
			AnalysisType: analysisType, Status: models.StatusQueued,
			Progress: 0, Stage: "Antre", CreatedAt: time.Now(),
			Summary: models.Summary{DetectionReport: []string{}},
			Counts:  map[string]int{}, StoredPath: stored, MetadataVersion: -1,
			Classes: []models.Class{}, Methods: []models.Method{},
			Fields: []models.Field{}, Offsets: []models.Offset{},
			Protection: []models.ProtectionFinding{}, Strings: []string{},
		}
		s.Manager.Add(job)
		summaries = append(summaries, job.Summarize())
	}
	writeJSON(w, http.StatusCreated, map[string]any{"jobs": summaries})
}

func (s *Server) reanalyze(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID           string `json:"id"`
		AnalysisType string `json:"analysisType"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil || body.ID == "" {
		writeError(w, http.StatusBadRequest, "body {id, analysisType} wajib")
		return
	}
	if body.AnalysisType == "" {
		body.AnalysisType = "auto"
	}
	if !validAnalysisTypes[body.AnalysisType] {
		writeError(w, http.StatusBadRequest, "analysisType tidak valid: "+body.AnalysisType)
		return
	}
	job, problem := s.Manager.ResetForReanalysis(body.ID, body.AnalysisType)
	switch problem {
	case "not_found":
		writeError(w, http.StatusNotFound, "job tidak ditemukan")
		return
	case "running":
		writeError(w, http.StatusConflict, "job sedang berjalan")
		return
	case "file_missing":
		writeError(w, http.StatusGone, "file upload sudah tidak ada")
		return
	}
	s.Manager.Enqueue(body.ID)
	writeJSON(w, http.StatusAccepted, job.Summarize())
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) (*models.Job, bool) {
	job, ok := s.Manager.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "job tidak ditemukan")
		return nil, false
	}
	// Normalise nil slices for JSON consumers.
	if job.Classes == nil {
		job.Classes = []models.Class{}
	}
	if job.Methods == nil {
		job.Methods = []models.Method{}
	}
	if job.Fields == nil {
		job.Fields = []models.Field{}
	}
	if job.Offsets == nil {
		job.Offsets = []models.Offset{}
	}
	if job.Protection == nil {
		job.Protection = []models.ProtectionFinding{}
	}
	if job.Summary.DetectionReport == nil {
		job.Summary.DetectionReport = []string{}
	}
	if job.Counts == nil {
		job.Counts = map[string]int{}
	}
	return job, true
}

func (s *Server) detail(w http.ResponseWriter, r *http.Request) {
	if job, ok := s.getJob(w, r); ok {
		writeJSON(w, http.StatusOK, job.Detail())
	}
}

func (s *Server) progressSSE(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.Manager.Get(id); !ok {
		writeError(w, http.StatusNotFound, "job tidak ditemukan")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming tidak didukung")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	last := ""
	for {
		job, ok := s.Manager.Get(id)
		if !ok {
			return
		}
		payload, _ := json.Marshal(map[string]any{
			"progress": job.Progress, "stage": job.Stage, "status": job.Status,
		})
		if string(payload) != last {
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
			last = string(payload)
		}
		if job.Status == models.StatusCompleted || job.Status == models.StatusFailed || job.Status == models.StatusCancelled {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (s *Server) cancel(w http.ResponseWriter, r *http.Request) {
	status, ok := s.Manager.Cancel(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "job tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": status})
}

func (s *Server) deleteJob(w http.ResponseWriter, r *http.Request) {
	if !s.Manager.Delete(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, "job tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": r.PathValue("id")})
}

// --- paginated list endpoints ---

type pageParams struct {
	search   string
	page     int
	pageSize int
	sortDesc bool
}

func parsePage(r *http.Request) pageParams {
	q := r.URL.Query()
	p := pageParams{search: strings.ToLower(q.Get("search")), page: 1, pageSize: 50}
	if v, err := strconv.Atoi(q.Get("page")); err == nil && v > 0 {
		p.page = v
	}
	if v, err := strconv.Atoi(q.Get("pageSize")); err == nil && v > 0 {
		p.pageSize = v
		if p.pageSize > 500 {
			p.pageSize = 500
		}
	}
	sortParam := q.Get("sort")
	p.sortDesc = sortParam == "-name" || sortParam == "name_desc" || sortParam == "desc"
	return p
}

func paginate[T any](items []T, p pageParams, match func(T) string, name func(T) string) map[string]any {
	filtered := make([]T, 0, len(items))
	for _, it := range items {
		if p.search == "" || strings.Contains(strings.ToLower(match(it)), p.search) {
			filtered = append(filtered, it)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if p.sortDesc {
			return name(filtered[i]) > name(filtered[j])
		}
		return name(filtered[i]) < name(filtered[j])
	})
	total := len(filtered)
	start := (p.page - 1) * p.pageSize
	if start > total {
		start = total
	}
	end := start + p.pageSize
	if end > total {
		end = total
	}
	page := filtered[start:end]
	if page == nil {
		page = []T{}
	}
	return map[string]any{"items": page, "total": total, "page": p.page, "pageSize": p.pageSize}
}

func (s *Server) classes(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, paginate(job.Classes, parsePage(r),
		func(c models.Class) string { return c.Namespace + " " + c.Name },
		func(c models.Class) string { return c.Name }))
}

func (s *Server) methods(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, paginate(job.Methods, parsePage(r),
		func(m models.Method) string { return m.Namespace + " " + m.ClassName + " " + m.Name },
		func(m models.Method) string { return m.Name }))
}

func (s *Server) fields(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, paginate(job.Fields, parsePage(r),
		func(f models.Field) string { return f.Namespace + " " + f.ClassName + " " + f.Name },
		func(f models.Field) string { return f.Name }))
}

func (s *Server) offsets(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, paginate(job.Offsets, parsePage(r),
		func(o models.Offset) string { return o.Symbol + " " + o.ClassName + " " + o.MethodName },
		func(o models.Offset) string { return o.Symbol }))
}

func (s *Server) protection(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": job.Protection})
}

func (s *Server) raw(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"content": exporter.RawDump(job)})
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	job, ok := s.getJob(w, r)
	if !ok {
		return
	}
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		format = "txt"
	}
	scope := strings.ToLower(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = "complete"
	}
	switch scope {
	case "complete", "classes", "methods", "fields", "offsets":
	default:
		writeError(w, http.StatusBadRequest, "scope tidak valid: "+scope)
		return
	}
	data, ext, mime, err := exporter.Export(job, format, scope)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	base := strings.TrimSuffix(job.FileName, filepath.Ext(job.FileName))
	filename := sanitizeFileName(base + "_dump." + ext)
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	jobs := s.Manager.List()
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].CreatedAt.After(jobs[j].CreatedAt) })
	items := make([]models.JobSummary, 0, len(jobs))
	for _, j := range jobs {
		items = append(items, j.Summarize())
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	jobs := s.Manager.List()
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].CreatedAt.After(jobs[j].CreatedAt) })
	successful, failed, totalClasses, totalMethods := 0, 0, 0, 0
	perDay := map[string]int{}
	for _, j := range jobs {
		switch j.Status {
		case models.StatusCompleted:
			successful++
		case models.StatusFailed:
			failed++
		}
		totalClasses += len(j.Classes)
		totalMethods += len(j.Methods)
		perDay[j.CreatedAt.Format("2006-01-02")]++
	}
	type activityDay struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}
	activity := []activityDay{}
	today := time.Now()
	for i := 13; i >= 0; i-- {
		d := today.AddDate(0, 0, -i).Format("2006-01-02")
		activity = append(activity, activityDay{Date: d, Count: perDay[d]})
	}
	recent := []models.JobSummary{}
	for i, j := range jobs {
		if i >= 10 {
			break
		}
		recent = append(recent, j.Summarize())
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"totalAnalyses": len(jobs), "successful": successful, "failed": failed,
		"totalClasses": totalClasses, "totalMethods": totalMethods,
		"activity": activity, "recent": recent,
	})
}
