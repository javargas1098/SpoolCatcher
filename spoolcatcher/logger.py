import logging
import os
from datetime import datetime
from pathlib import Path
from .config import Config


class Logger:
    def __init__(self, config: Config):
        self.config = config
        self._setup_logging()
    
    def _setup_logging(self):
        log_dir = Path(self.config.paths.base) / self.config.paths.logs
        log_dir.mkdir(parents=True, exist_ok=True)
        
        log_file = log_dir / f"{datetime.now().strftime('%Y%m%d')}.log"
        
        logging.basicConfig(
            level=logging.INFO,
            format='%(asctime)s - %(levelname)s - %(message)s',
            handlers=[
                logging.FileHandler(log_file),
                logging.StreamHandler()
            ]
        )
        
        self.logger = logging.getLogger(__name__)
    
    def infof(self, msg: str, *args):
        self.logger.info(msg % args if args else msg)
    
    def errorf(self, msg: str, *args):
        self.logger.error(msg % args if args else msg)
    
    def warnf(self, msg: str, *args):
        self.logger.warning(msg % args if args else msg)
    
    def debugf(self, msg: str, *args):
        self.logger.debug(msg % args if args else msg)
    
    def print_job(self, job_id: str, message: str):
        self.logger.info(f"JOB {job_id}: {message}")