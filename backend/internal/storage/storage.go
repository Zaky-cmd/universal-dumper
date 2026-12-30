// Package storage persists job results as JSON files in results/<id>.json
// and manages the uploads/<jobid>/ directories.
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"universal-dumper/internal/models"
)

// Store owns the on-disk layout.
type Store struct {
	UploadDir string
	ResultDir string
}

// New creates the directories if needed.
func New(uploadDir, resultDir string) (*Store, error) {
	for _, d := range []string{uploadDir, resultDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	return &Store{UploadDir: uploadDir, ResultDir: resultDir}, nil
}

// JobUploadDir returns (creating) uploads/<id>/.
func (s *Store) JobUploadDir(id string) (string, error) {
	dir := filepath.Join(s.UploadDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// Save writes results/<id>.json atomically (temp file + rename).
func (s *Store) Save(j *models.Job) error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.ResultDir, j.ID+".json.tmp")
	final := filepath.Join(s.ResultDir, j.ID+".json")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

// LoadAll reads every persisted job at startup. Corrupt files are skipped
// with a warning to stderr rather than crashing the server.
func (s *Store) LoadAll() ([]*models.Job, error) {
	entries, err := os.ReadDir(s.ResultDir)
	if err != nil {
		return nil, err
	}
	var jobs []*models.Job
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.ResultDir, e.Name()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "storage: skip %s: %v\n", e.Name(), err)
			continue
		}
		var j models.Job
		if err := json.Unmarshal(data, &j); err != nil {
			fmt.Fprintf(os.Stderr, "storage: skip corrupt %s: %v\n", e.Name(), err)
			continue
		}
		// A job that was mid-flight when the server stopped is failed,
		// not silently resumed.
		if j.Status == models.StatusRunning || j.Status == models.StatusQueued {
			j.Status = models.StatusFailed
			j.Error = "server berhenti saat analisis berjalan"
			j.Stage = "Gagal"
		}
		jobs = append(jobs, &j)
	}
	return jobs, nil
}

// Delete removes the result file and the upload directory of a job.
func (s *Store) Delete(id string) error {
	_ = os.Remove(filepath.Join(s.ResultDir, id+".json"))
	return os.RemoveAll(filepath.Join(s.UploadDir, id))
}
