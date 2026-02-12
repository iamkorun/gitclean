package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/iamkorun/gitclean/internal/config"
)

// DeletedBranch records info needed to restore a deleted branch.
type DeletedBranch struct {
	Name      string `json:"name"`
	SHA       string `json:"sha"`
	Remote    string `json:"remote"`
	WasRemote bool   `json:"was_remote"`
}

// Record represents a single cleanup session.
type Record struct {
	Timestamp time.Time       `json:"timestamp"`
	Deleted   []DeletedBranch `json:"deleted"`
}

// History holds all cleanup records.
type History struct {
	Records []Record `json:"records"`
}

// Save writes the deletion record to history file.
func Save(deleted []DeletedBranch) error {
	if err := config.EnsureConfigDir(); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	histFile := config.HistoryFile()
	h := load(histFile)

	h.Records = append(h.Records, Record{
		Timestamp: time.Now(),
		Deleted:   deleted,
	})

	// Keep only last 50 records
	if len(h.Records) > 50 {
		h.Records = h.Records[len(h.Records)-50:]
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling history: %w", err)
	}

	if err := os.WriteFile(histFile, data, 0644); err != nil {
		return fmt.Errorf("writing history file: %w", err)
	}

	return nil
}

// LastRecord returns the most recent deletion record, or nil if none.
func LastRecord() *Record {
	h := load(config.HistoryFile())
	if len(h.Records) == 0 {
		return nil
	}
	return &h.Records[len(h.Records)-1]
}

// ListRecords returns all history records.
func ListRecords() []Record {
	h := load(config.HistoryFile())
	return h.Records
}

func load(path string) History {
	var h History

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return h
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return h
	}

	_ = json.Unmarshal(data, &h)
	return h
}
