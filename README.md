# SpoolCatcher

Emula una impresora tipo RAW/9100 y captura los trabajos en texto plano.

## Requisitos
- Python 3.11+
- **Herramientas de conversión** (instala idealmente todas):
  - `pdftotext` (Poppler) — preferida para PDF
  - `mutool` (MuPDF) — alternativa para PDF y soporte PS vía conversión
  - `gs` (Ghostscript) — para PS→PDF y fallback
  - `pcl6` (GhostPCL, opcional) — para PCL→PDF
  - `tesseract` (opcional) — OCR fallback si el PDF es escaneado

> En Windows puedes instalar Poppler/MuPDF/Ghostscript con paquetes MSI o choco; en macOS con Homebrew; en Linux con apt/dnf/pacman.

## Instalación Local

```bash
# Instalar dependencias Python
pip install -r requirements.txt

# Ajustar configuración si es necesario
# Editar config.yaml

# Ejecutar
python main.py --config config.yaml
```

## Docker Compose

```bash
# Construir y ejecutar
docker-compose up -d

# Ver logs
docker-compose logs -f

# Detener
docker-compose down
```

## Puertos
- **9100**: Puerto RAW de impresora (TCP)
- **8080**: Interfaz web para ver trabajos capturados

## Estructura de archivos
```
data/
├── raw/     # Archivos originales capturados
├── txt/     # Texto extraído
├── json/    # Metadatos de trabajos
└── tmp/     # Archivos temporales
```
