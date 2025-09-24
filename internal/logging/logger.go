package logging

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/plexa/spoolcatcher/internal/config"
)

type Logger struct{}

func New(cfg *config.Config) (*Logger, *os.File, error) {
	if err := os.MkdirAll(filepath.Join(cfg.Paths.Base, cfg.Paths.Logs), 0755); err != nil {
		return nil, nil, err
	}
	logPath := filepath.Join(cfg.Paths.Base, cfg.Paths.Logs, time.Now().Format("20060102")+".log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, nil, err
	}
	log.SetOutput(f)
	return &Logger{}, f, nil
}

func (l *Logger) Infof(f string, a ...any)  { log.Printf("INFO "+f, a...) }
func (l *Logger) Errorf(f string, a ...any) { log.Printf("ERROR "+f, a...) }
func (l *Logger) Warnf(f string, a ...any)  { log.Printf("WARN "+f, a...) }
func (l *Logger) Debugf(f string, a ...any) { log.Printf("DEBUG "+f, a...) }
func (l *Logger) PrintJob(id, s string)     { log.Printf("JOB %s: %s", id, s) }
func (l *Logger) String() string            { return fmt.Sprintf("Logger") }
