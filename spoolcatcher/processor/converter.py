import subprocess
import os
from pathlib import Path
from ..config import Config


class Converter:
    def __init__(self, config: Config):
        self.config = config
    
    def _bin_path(self, name: str) -> str:
        if not self.config.paths.bin:
            return name
        return os.path.join(self.config.paths.bin, name)
    
    def _run_command(self, cmd: list, timeout: int = 120) -> None:
        try:
            subprocess.run(cmd, check=True, timeout=timeout, 
                         capture_output=True, text=True)
        except subprocess.CalledProcessError as e:
            raise Exception(f"Command failed: {' '.join(cmd)}: {e}")
    
    def pdf_to_text(self, pdf_path: str, txt_path: str) -> None:
        # Try pdftotext first
        if self.config.converters.pdf.prefer == "pdftotext":
            try:
                self._run_command([
                    self._bin_path("pdftotext"), "-layout", pdf_path, txt_path
                ])
                return
            except:
                pass
        
        # Fallback to mutool
        try:
            self._run_command([
                self._bin_path("mutool"), "convert", "-o", txt_path, 
                "-F", "text", pdf_path
            ])
        except Exception as e:
            raise Exception("No PDF converter succeeded")
    
    def ps_to_pdf(self, ps_path: str, pdf_path: str) -> None:
        self._run_command([
            self._bin_path("gs"), "-dBATCH", "-dNOPAUSE", 
            "-sDEVICE=pdfwrite", f"-sOutputFile={pdf_path}", ps_path
        ])
    
    def pcl_to_pdf(self, pcl_path: str, pdf_path: str) -> None:
        self._run_command([
            self._bin_path("pcl6"), "-sDEVICE=pdfwrite", 
            f"-sOutputFile={pdf_path}", pcl_path
        ])
    
    def ocr_pdf_to_text(self, pdf_path: str, txt_path: str) -> None:
        base = txt_path.rsplit('.', 1)[0]
        self._run_command([
            self._bin_path("tesseract"), pdf_path, base, "-l", "spa+eng"
        ])