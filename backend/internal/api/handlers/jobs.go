package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"sync"
	"time"

	"universal-dumper/internal/analyzer/protection"
	"universal-dumper/internal/extractor"
	"universal-dumper/internal/models"
	"universal-dumper/internal/storage"
)

// Manager owns jobs, the worker pool and cancellation.
type Manager struct {
	store   *storage.Store
	timeout time.Duration
	mu      sync.Mutex
	jobs    map[string]*models.Job
	cancels map[string]context.CancelFunc
	queue   chan string
}

// NewManager creates the manager, loads persisted jobs and starts workers.
func NewManager(store *storage.Store, workers int, timeout time.Duration) (*Manager, error) {
	m := &Manager{
		store: store, timeout: timeout,
		jobs: map[string]*models.Job{}, cancels: map[string]context.CancelFunc{},
		queue: make(chan string, 256),
	}
	loaded, err := store.LoadAll()
	if err != nil {
		return nil, err
	}
	for _, j := range loaded {
		m.jobs[j.ID] = j
	}
	if workers < 1 {
		workers = 1
	}
	for i := 0; i < workers; i++ {
		go m.worker()
	}
	return m, nil
}

// NewID returns a random 32-char hex job id.
func NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Add registers a job, persists it and enqueues analysis.
func (m *Manager) Add(j *models.Job) {
	m.mu.Lock()
	m.jobs[j.ID] = j
	m.mu.Unlock()
	m.persist(j)
	m.queue <- j.ID
}

// Enqueue re-queues an existing (reset) job.
func (m *Manager) Enqueue(id string) { m.queue <- id }

// Get returns a snapshot copy of a job.
func (m *Manager) Get(id string) (*models.Job, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j, ok := m.jobs[id]
	if !ok {
		return nil, false
	}
	cp := *j
	return &cp, true
}

// List returns snapshots of all jobs.
func (m *Manager) List() []*models.Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*models.Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		cp := *j
		out = append(out, &cp)
	}
	return out
}

// Cancel cancels a queued/running job. Returns the resulting status.
func (m *Manager) Cancel(id string) (string, bool) {
	m.mu.Lock()
	j, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return "", false
	}
	if j.Status == models.StatusQueued || j.Status == models.StatusRunning {
		j.Status = models.StatusCancelled
		j.Stage = "Dibatalkan"
		now := time.Now()
		j.FinishedAt = &now
		if cancel, ok := m.cancels[id]; ok {
			cancel()
		}
	}
	status := j.Status
	m.mu.Unlock()
	if snap, ok := m.Get(id); ok {
		m.persist(snap)
	}
	return status, true
}

// Delete cancels and removes a job plus its files.
func (m *Manager) Delete(id string) bool {
	m.mu.Lock()
	_, ok := m.jobs[id]
	if ok {
		delete(m.jobs, id)
		if cancel, ok := m.cancels[id]; ok {
			cancel()
			delete(m.cancels, id)
		}
	}
	m.mu.Unlock()
	if !ok {
		return false
	}
	if err := m.store.Delete(id); err != nil {
		log.Printf("delete job %s files: %v", id, err)
	}
	return true
}

// ResetForReanalysis clears result fields and marks the job queued.
// Returns false when missing, "running" when busy.
func (m *Manager) ResetForReanalysis(id, analysisType string) (*models.Job, string) {
	m.mu.Lock()
	j, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return nil, "not_found"
	}
	if j.Status == models.StatusRunning || j.Status == models.StatusQueued {
		m.mu.Unlock()
		return nil, "running"
	}
	if _, err := os.Stat(j.StoredPath); err != nil {
		m.mu.Unlock()
		return nil, "file_missing"
	}
	j.AnalysisType = analysisType
	j.Status = models.StatusQueued
	j.Progress = 0
	j.Stage = "Antre"
	j.Error = ""
	j.StartedAt, j.FinishedAt = nil, nil
	j.DurationMs = 0
	j.Summary = models.Summary{DetectionReport: []string{}}
	j.Counts = map[string]int{}
	j.Classes, j.Methods, j.Fields, j.Offsets = nil, nil, nil, nil
	j.Protection, j.Strings, j.Sections, j.Imports, j.Warnings, j.SymbolNames = nil, nil, nil, nil, nil, nil
	j.HasSymtab, j.IsManaged, j.MetadataValid = false, false, false
	j.MetadataVersion = -1
	cp := *j
	m.mu.Unlock()
	m.persist(&cp)
	return &cp, ""
}

func (m *Manager) persist(j *models.Job) {
	if err := m.store.Save(j); err != nil {
		log.Printf("persist job %s: %v", j.ID, err)
	}
}

func (m *Manager) worker() {
	for id := range m.queue {
		m.runJob(id)
	}
}

func (m *Manager) runJob(id string) {
	m.mu.Lock()
	j, ok := m.jobs[id]
	if !ok || j.Status == models.StatusCancelled {
		m.mu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), m.timeout)
	m.cancels[id] = cancel
	now := time.Now()
	j.Status = models.StatusRunning
	j.Stage = "Memulai analisis"
	j.Progress = 5
	j.StartedAt = &now
	j.FinishedAt = nil
	storedPath, fileName, analysisType := j.StoredPath, j.FileName, j.AnalysisType
	m.mu.Unlock()
	defer func() {
		cancel()
		m.mu.Lock()
		delete(m.cancels, id)
		m.mu.Unlock()
	}()
	if snap, ok := m.Get(id); ok {
		m.persist(snap)
	}

	progress := func(p int, stage string) {
		m.mu.Lock()
		if cur, ok := m.jobs[id]; ok && cur.Status == models.StatusRunning {
			cur.Progress = p
			cur.Stage = stage
		}
		m.mu.Unlock()
	}

	data, err := os.ReadFile(storedPath)
	var result *models.Job
	if err == nil {
		result, err = extractor.Analyze(ctx, fileName, data, analysisType, progress)
	}
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}

	m.mu.Lock()
	cur, exists := m.jobs[id]
	if !exists {
		m.mu.Unlock()
		return // deleted while running; do not resurrect
	}
	finished := time.Now()
	cur.FinishedAt = &finished
	if cur.StartedAt != nil {
		cur.DurationMs = finished.Sub(*cur.StartedAt).Milliseconds()
	}
	switch {
	case cur.Status == models.StatusCancelled:
		cur.Stage = "Dibatalkan"
	case err != nil && (ctx.Err() == context.Canceled):
		cur.Status = models.StatusCancelled
		cur.Stage = "Dibatalkan"
	case err != nil:
		cur.Status = models.StatusFailed
		cur.Stage = "Gagal"
		if ctx.Err() == context.DeadlineExceeded {
			cur.Error = "analisis melebihi batas waktu " + m.timeout.String()
		} else {
			cur.Error = err.Error()
		}
	default:
		// Copy analysis results into the persistent job record.
		cur.Summary = result.Summary
		cur.Counts = result.Counts
		cur.Classes, cur.Methods, cur.Fields, cur.Offsets = result.Classes, result.Methods, result.Fields, result.Offsets
		cur.Strings, cur.Sections, cur.Imports = result.Strings, result.Sections, result.Imports
		cur.Warnings, cur.SymbolNames = result.Warnings, result.SymbolNames
		cur.HasSymtab, cur.IsManaged = result.HasSymtab, result.IsManaged
		cur.MetadataVersion, cur.MetadataValid = result.MetadataVersion, result.MetadataValid
		cur.Protection = protection.Analyze(cur)
		cur.Counts["protection"] = len(cur.Protection)
		cur.Status = models.StatusCompleted
		cur.Progress = 100
		cur.Stage = "Selesai"
		cur.Error = ""
	}
	snap := *cur
	m.mu.Unlock()
	m.persist(&snap)
}
