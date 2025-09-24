package processor

import (
"context"
"fmt"
"os"
"path/filepath"
"time"


"github.com/plexa/spoolcatcher/internal/config"
"github.com/plexa/spoolcatcher/internal/logging"
"github.com/plexa/spoolcatcher/internal/storage"
"github.com/plexa/spoolcatcher/pkg/job"
)

type Pipeline struct {
cfg *config.Config
log *logging.Logger
conv *Converter
norm *Normalizer
writer *storage.Writer
}

func NewPipeline(cfg *config.Config, log *logging.Logger, conv *Converter, norm *Normalizer, writer *storage.Writer) *Pipeline {
return &Pipeline{cfg: cfg, log: log, conv: conv, norm: norm, writer: writer}
}


func (p *Pipeline) Handle(raw []byte, meta *job.Metadata) error {
ctx := context.Background()
format := DetectFormat(raw)
meta.Format = format


// Guardar RAW si aplica
rawPath := p.writer.RawPath(meta)
if p.cfg.Server.SaveRaw {
if err := os.WriteFile(rawPath, raw, 0644); err != nil { return err }
}


txtPath := p.writer.TxtPath(meta)
tmpDir := filepath.Join(p.writer.Base(), "data", "tmp")
_ = os.MkdirAll(tmpDir, 0755)


switch format {
case FmtPDF:
pdfPath := rawPath
if !p.cfg.Server.SaveRaw {
pdfPath = filepath.Join(tmpDir, filepath.Base(rawPath)+".pdf")
if err := os.WriteFile(pdfPath, raw, 0644); err != nil { return err }
}
if err := p.conv.PDFToText(ctx, pdfPath, txtPath); err != nil {
if p.cfg.Server.OCRFallback {
if err2 := p.conv.OCRPDFToText(ctx, pdfPath, txtPath); err2 != nil { return fmt.Errorf("pdf->txt failed (%v), ocr failed (%v)", err, err2) }
} else { return err }
}


case FmtPS:
pdfOut := filepath.Join(tmpDir, filepath.Base(rawPath)+".pdf")
if err := p.conv.PSToPDF(ctx, rawPath, pdfOut); err != nil { return fmt.Errorf("ps->pdf: %w", err) }
if err := p.conv.PDFToText(ctx, pdfOut, txtPath); err != nil {
if p.cfg.Server.OCRFallback {
if err2 := p.conv.OCRPDFToText(ctx, pdfOut, txtPath); err2 != nil { return fmt.Errorf("ps->pdf->txt failed (%v), ocr failed (%v)", err, err2) }
} else { return err }
}


case FmtPCL:
pdfOut := filepath.Join(tmpDir, filepath.Base(rawPath)+".pdf")
if err := p.conv.PCLToPDF(ctx, rawPath, pdfOut); err != nil { return fmt.Errorf("pcl->pdf: %w", err) }
if err := p.conv.PDFToText(ctx, pdfOut, txtPath); err != nil {
if p.cfg.Server.OCRFallback {
if err2 := p.conv.OCRPDFToText(ctx, pdfOut, txtPath); err2 != nil { return fmt.Errorf("pcl->pdf->txt failed (%v), ocr failed (%v)", err, err2) }
} else { return err }
}


default:
return fmt.Errorf("unsupported/unknown spool format: %s — usa driver PS/PDF", format)
}


// Normalizar
b, err := os.ReadFile(txtPath)
if err != nil { return err }
clean := p.norm.Clean(string(b))
if err := os.WriteFile(txtPath, []byte(clean), 0644); err != nil { return err }


meta.CreatedAt = time.Now()
if err := p.writer.WriteMeta(meta); err != nil { return err }
return nil
}