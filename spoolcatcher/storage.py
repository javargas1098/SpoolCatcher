import json
import os
from datetime import datetime
from pathlib import Path
from .config import Config
from .job import Metadata


class Writer:
    def __init__(self, config: Config):
        self.config = config
    
    def base(self) -> str:
        return self.config.paths.base
    
    def _filename(self, meta: Metadata, ext: str) -> str:
        ts = datetime.now().strftime("%Y%m%d_%H%M%S")
        return f"{ts}_{meta.id}{ext}"
    
    def raw_path(self, meta: Metadata) -> str:
        return os.path.join(
            self.config.paths.base, 
            self.config.paths.data, 
            "raw", 
            self._filename(meta, ".raw")
        )
    
    def txt_path(self, meta: Metadata) -> str:
        return os.path.join(
            self.config.paths.base, 
            self.config.paths.data, 
            "txt", 
            self._filename(meta, ".txt")
        )
    
    def json_path(self, meta: Metadata) -> str:
        return os.path.join(
            self.config.paths.base, 
            self.config.paths.data, 
            "json", 
            self._filename(meta, ".json")
        )
    
    def write_meta(self, meta: Metadata) -> None:
        data = {
            "id": meta.id,
            "user": meta.user,
            "host": meta.host,
            "size": meta.size,
            "format": meta.format,
            "created_at": meta.created_at.isoformat(),
            "filename": meta.filename
        }
        
        with open(self.json_path(meta), 'w') as f:
            json.dump(data, f, indent=2)