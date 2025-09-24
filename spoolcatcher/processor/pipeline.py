import os
from pathlib import Path
from .detector import detect_format, FMT_PDF, FMT_PS, FMT_PCL
from .converter import Converter
from .normalizer import Normalizer
from ..storage import Writer
from ..job import Metadata
from ..config import Config


class Pipeline:
    def __init__(self, config: Config, converter: Converter, 
                 normalizer: Normalizer, writer: Writer):
        self.config = config
        self.converter = converter
        self.normalizer = normalizer
        self.writer = writer
    
    def handle(self, raw_data: bytes, meta: Metadata) -> None:
        format_type = detect_format(raw_data)
        meta.format = format_type
        
        # Save raw if enabled
        raw_path = self.writer.raw_path(meta)
        if self.config.server.save_raw:
            with open(raw_path, 'wb') as f:
                f.write(raw_data)
        
        txt_path = self.writer.txt_path(meta)
        tmp_dir = Path(self.writer.base()) / "data" / "tmp"
        tmp_dir.mkdir(parents=True, exist_ok=True)
        
        if format_type == FMT_PDF:
            pdf_path = raw_path if self.config.server.save_raw else str(tmp_dir / f"{Path(raw_path).name}.pdf")
            if not self.config.server.save_raw:
                with open(pdf_path, 'wb') as f:
                    f.write(raw_data)
            
            try:
                self.converter.pdf_to_text(pdf_path, txt_path)
            except Exception as e:
                if self.config.server.ocr_fallback:
                    try:
                        self.converter.ocr_pdf_to_text(pdf_path, txt_path)
                    except Exception as e2:
                        raise Exception(f"PDF->TXT failed ({e}), OCR failed ({e2})")
                else:
                    raise e
        
        elif format_type == FMT_PS:
            pdf_out = str(tmp_dir / f"{Path(raw_path).name}.pdf")
            self.converter.ps_to_pdf(raw_path, pdf_out)
            try:
                self.converter.pdf_to_text(pdf_out, txt_path)
            except Exception as e:
                if self.config.server.ocr_fallback:
                    try:
                        self.converter.ocr_pdf_to_text(pdf_out, txt_path)
                    except Exception as e2:
                        raise Exception(f"PS->PDF->TXT failed ({e}), OCR failed ({e2})")
                else:
                    raise e
        
        elif format_type == FMT_PCL:
            pdf_out = str(tmp_dir / f"{Path(raw_path).name}.pdf")
            self.converter.pcl_to_pdf(raw_path, pdf_out)
            try:
                self.converter.pdf_to_text(pdf_out, txt_path)
            except Exception as e:
                if self.config.server.ocr_fallback:
                    try:
                        self.converter.ocr_pdf_to_text(pdf_out, txt_path)
                    except Exception as e2:
                        raise Exception(f"PCL->PDF->TXT failed ({e}), OCR failed ({e2})")
                else:
                    raise e
        
        else:
            raise Exception(f"Unsupported format: {format_type}")
        
        # Normalize text
        with open(txt_path, 'r', encoding='utf-8', errors='ignore') as f:
            text = f.read()
        
        clean_text = self.normalizer.clean(text)
        
        with open(txt_path, 'w', encoding='utf-8') as f:
            f.write(clean_text)
        
        # Save metadata
        self.writer.write_meta(meta)