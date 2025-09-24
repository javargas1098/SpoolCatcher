package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/plexa/spoolcatcher/internal/config"
	"github.com/plexa/spoolcatcher/pkg/job"
)

type Writer struct{ cfg *config.Config }

func NewWriter(cfg *config.Config, _ any) *Writer { return &Writer{cfg: cfg} }

func (w *Writer) Base() string { return w.cfg.Paths.Base }

func DataDir(cfg *config.Config, kind string) string {
	return filepath.Join(cfg.Paths.Base, cfg.Paths.Data, kind)
}

func (w *Writer) RawPath(meta *job.Metadata) string {
	return filepath.Join(w.cfg.Paths.Base, w.cfg.Paths.Data, "raw", w.filename(meta, ".raw"))
}

func (w *Writer) TxtPath(meta *job.Metadata) string {
	return filepath.Join(w.cfg.Paths.Base, w.cfg.Paths.Data, "txt", w.filename(meta, ".txt"))
}

func (w *Writer) JsonPath(meta *job.Metadata) string {
	return filepath.Join(w.cfg.Paths.Base, w.cfg.Paths.Data, "json", w.filename(meta, ".json"))
}

func (w *Writer) filename(meta *job.Metadata, ext string) string {
	ts := time.Now().Format("20060102_150405")
	return fmt.Sprintf("%s_%s%s", ts, meta.ID, ext)
}

func (w *Writer) WriteMeta(meta *job.Metadata) error {
	b, err := json.MarshalIndent(meta, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(w.JsonPath(meta), b, 0644)
}
