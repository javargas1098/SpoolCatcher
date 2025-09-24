package processor


import (
"bytes"
"context"
"errors"
"fmt"
"os/exec"
"path/filepath"
"time"


"github.com/plexa/spoolcatcher/internal/config"
)


type Converter struct {
cfg *config.Config
}


func NewConverter(cfg *config.Config, _ any) *Converter { return &Converter{cfg: cfg} }


func (c *Converter) PDFToText(ctx context.Context, inPath, outPath string) error {
// 1) pdftotext preferido
if c.cfg.Converters.PDF.Prefer == "pdftotext" {
if err := run(ctx, c.bin("pdftotext"), "-layout", inPath, outPath); err == nil { return nil }
}
// 2) mutool fallback
if err := run(ctx, c.bin("mutool"), "convert", "-o", outPath, "-F", "text", inPath); err == nil { return nil }
return errors.New("no PDF converter succeeded")
}


func (c *Converter) PSToPDF(ctx context.Context, inPS, outPDF string) error {
return run(ctx, c.bin("gs"), "-dBATCH", "-dNOPAUSE", "-sDEVICE=pdfwrite", "-sOutputFile="+outPDF, inPS)
}


func (c *Converter) PCLToPDF(ctx context.Context, inPCL, outPDF string) error {
return run(ctx, c.bin("pcl6"), "-sDEVICE=pdfwrite", "-sOutputFile="+outPDF, inPCL)
}


func (c *Converter) OCRPDFToText(ctx context.Context, inPDF, outTXT string) error {
// tesseract escribe sin extensión; usamos tmp base
base := outTXT[:len(outTXT)-len(filepath.Ext(outTXT))]
if err := run(ctx, c.bin("tesseract"), inPDF, base, "-l", "spa+eng"); err != nil { return err }
// Tesseract crea base.txt
return nil
}


func (c *Converter) bin(name string) string {
if c.cfg.Paths.Bin == "" { return name }
return filepath.Join(c.cfg.Paths.Bin, name)
}


func run(ctx context.Context, bin string, args ...string) error {
ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
defer cancel()
cmd := exec.CommandContext(ctx, bin, args...)
cmd.Stdout = &bytes.Buffer{}
cmd.Stderr = &bytes.Buffer{}
if err := cmd.Run(); err != nil {
return fmt.Errorf("%s %v: %w", bin, args, err)
}
return nil
}