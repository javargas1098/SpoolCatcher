package processor

import (
	"bytes"
)

const (
	FmtUnknown = "unknown"
	FmtPDF     = "pdf"
	FmtPS      = "ps"
	FmtPCL     = "pcl"
	FmtEMF     = "emf"
)

func DetectFormat(raw []byte) string {
	b := raw
	b = bytes.TrimSpace(b)
	if len(b) < 8 {
		return FmtUnknown
	}
	// PDF magic
	if bytes.HasPrefix(b, []byte("%PDF-")) {
		return FmtPDF
	}
	// PostScript magic
	if bytes.HasPrefix(b, []byte("%!PS")) {
		return FmtPS
	}
	// PCL suele iniciar con ESC (0x1B) y secuencias HP; heurística simple
	if b[0] == 0x1B {
		return FmtPCL
	}
	// EMF signature 0x464D4520 == " EMF"
	if bytes.Contains(b[:64], []byte(" EMF")) {
		return FmtEMF
	}
	return FmtUnknown
}
