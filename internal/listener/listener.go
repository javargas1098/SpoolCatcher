package listener

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/plexa/spoolcatcher/internal/config"
	"github.com/plexa/spoolcatcher/internal/logging"
	"github.com/plexa/spoolcatcher/internal/processor"
	"github.com/plexa/spoolcatcher/pkg/job"
)

func ListenAndServe(cfg *config.Config, logger *logging.Logger, pipe *processor.Pipeline) error {
	ln, err := net.Listen("tcp", cfg.Server.ListenAddr)
	if err != nil {
		return err
	}
	sem := make(chan struct{}, cfg.Server.MaxConcurrentJobs)
	for {
		conn, err := ln.Accept()
		if err != nil {
			logger.Errorf("accept: %v", err)
			continue
		}
		sem <- struct{}{}
		go func(c net.Conn) {
			defer func() { <-sem; c.Close() }()
			_ = c.SetDeadline(time.Now().Add(5 * time.Minute))
			id := uuid.New().String()
			logger.PrintJob(id, "connected")

			// Leer todo el spool
			buf := bufio.NewReader(c)
			raw, err := io.ReadAll(buf)
			if err != nil {
				logger.Errorf("read job %s: %v", id, err)
				return
			}
			sz := int64(len(raw))

			meta := &job.Metadata{ID: id, User: guessUser(c), Host: c.RemoteAddr().String(), Size: sz, CreatedAt: time.Now()}
			if err := pipe.Handle(raw, meta); err != nil {
				logger.Errorf("process job %s: %v", id, err)
			}
			logger.PrintJob(id, fmt.Sprintf("done (%d bytes)", sz))
		}(conn)
	}
}

func guessUser(c net.Conn) string {
	// En RAW/9100 no viene el usuario; permitimos override en normalizador o UI
	parts := strings.Split(c.RemoteAddr().String(), ":")
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}
