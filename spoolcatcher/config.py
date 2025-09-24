import yaml
import os
from pathlib import Path
from dataclasses import dataclass


@dataclass
class Server:
    listen_addr: str = ":9100"
    ui_addr: str = ":8080"
    max_concurrent_jobs: int = 8
    save_raw: bool = True
    ocr_fallback: bool = False


@dataclass
class Paths:
    base: str = "./"
    data: str = "data"
    logs: str = "logs"
    bin: str = "/usr/local/bin"


@dataclass
class PDFConverter:
    prefer: str = "pdftotext"

@dataclass
class PSConverter:
    prefer: str = "gs"

@dataclass
class PCLConverter:
    prefer: str = "pcl6"

@dataclass
class Converters:
    pdf: PDFConverter
    ps: PSConverter
    pcl: PCLConverter


@dataclass
class Config:
    server: Server
    paths: Paths
    converters: Converters

    @classmethod
    def load(cls, path: str):
        with open(path, 'r') as f:
            data = yaml.safe_load(f)
        
        server = Server(**data.get('server', {}))
        paths = Paths(**data.get('paths', {}))
        
        conv_data = data.get('converters', {})
        converters = Converters(
            pdf=PDFConverter(prefer=conv_data.get('pdf', {}).get('prefer', 'pdftotext')),
            ps=PSConverter(prefer=conv_data.get('ps', {}).get('prefer', 'gs')),
            pcl=PCLConverter(prefer=conv_data.get('pcl', {}).get('prefer', 'pcl6'))
        )
        
        paths.base = os.path.abspath(paths.base)
        return cls(server, paths, converters)