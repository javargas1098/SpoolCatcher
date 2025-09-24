# SpoolCatcher


Emula una impresora tipo RAW/9100 y captura los trabajos en texto plano.


## Requisitos
- Go 1.21+
- **Herramientas de conversión** (instala idealmente todas):
- `pdftotext` (Poppler) — preferida para PDF
- `mutool` (MuPDF) — alternativa para PDF y soporte PS vía conversión
- `gs` (Ghostscript) — para PS→PDF y fallback
- `pcl6` (GhostPCL, opcional) — para PCL→PDF
- `tesseract` (opcional) — OCR fallback si el PDF es escaneado


> En Windows puedes instalar Poppler/MuPDF/Ghostscript con paquetes MSI o choco; en macOS con Homebrew; en Linux con apt/dnf/pacman.


## Instalación
```bash
# Clonar y compilar
cd spoolcatcher
cp config.sample.yaml config.yaml
# Ajusta rutas de binarios si es necesario


# Compilar
go build -o ./bin/spoolcatcher ./cmd/spoolcatcher


# Ejecutar
./bin/spoolcatcher --config ./config.yaml
