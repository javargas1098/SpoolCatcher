FROM python:3.11-slim

# Install system dependencies for document conversion
RUN apt-get update && apt-get install -y \
    poppler-utils \
    mupdf-tools \
    ghostscript \
    tesseract-ocr \
    tesseract-ocr-spa \
    tesseract-ocr-eng \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

# Create data directories
RUN mkdir -p data/{raw,txt,json,tmp} logs

EXPOSE 9100 8080

CMD ["python", "main.py", "--config", "config.yaml"]