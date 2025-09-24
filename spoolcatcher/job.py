from dataclasses import dataclass
from datetime import datetime


@dataclass
class Metadata:
    id: str
    user: str = "unknown"
    host: str = ""
    size: int = 0
    format: str = "unknown"
    created_at: datetime = None
    filename: str = ""
    
    def __post_init__(self):
        if self.created_at is None:
            self.created_at = datetime.now()