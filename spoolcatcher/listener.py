import socket
import threading
import uuid
from datetime import datetime
from .config import Config
from .job import Metadata
from .processor.pipeline import Pipeline
from .logger import Logger


class Listener:
    def __init__(self, config: Config, pipeline: Pipeline, logger: Logger):
        self.config = config
        self.pipeline = pipeline
        self.logger = logger
        self.semaphore = threading.Semaphore(config.server.max_concurrent_jobs)
    
    def _guess_user(self, addr: str) -> str:
        return addr.split(':')[0] if ':' in addr else addr
    
    def _handle_connection(self, conn: socket.socket, addr: tuple):
        try:
            conn.settimeout(300)  # 5 minutes
            job_id = str(uuid.uuid4())
            self.logger.print_job(job_id, f"connected from {addr}")
            
            # Read all data
            data = b''
            while True:
                chunk = conn.recv(8192)
                if not chunk:
                    break
                data += chunk
            
            if not data:
                return
            
            meta = Metadata(
                id=job_id,
                user=self._guess_user(addr[0]),
                host=f"{addr[0]}:{addr[1]}",
                size=len(data),
                created_at=datetime.now()
            )
            
            self.pipeline.handle(data, meta)
            self.logger.print_job(job_id, f"done ({len(data)} bytes)")
            
        except Exception as e:
            self.logger.errorf(f"JOB {job_id}: error {e}")
        finally:
            conn.close()
            self.semaphore.release()
    
    def listen_and_serve(self):
        host, port = self.config.server.listen_addr.split(':')
        host = host or '0.0.0.0'
        port = int(port)
        
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        sock.bind((host, port))
        sock.listen(5)
        
        self.logger.infof(f"Listening on {host}:{port}")
        
        try:
            while True:
                conn, addr = sock.accept()
                self.semaphore.acquire()
                thread = threading.Thread(
                    target=self._handle_connection, 
                    args=(conn, addr)
                )
                thread.daemon = True
                thread.start()
        except KeyboardInterrupt:
            self.logger.infof("Shutting down...")
        finally:
            sock.close()