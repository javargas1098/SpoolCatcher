#!/usr/bin/env python3
import argparse
import logging
import os
import threading
from pathlib import Path

from spoolcatcher.config import Config
from spoolcatcher.storage import Writer
from spoolcatcher.processor.converter import Converter
from spoolcatcher.processor.normalizer import Normalizer
from spoolcatcher.processor.pipeline import Pipeline
from spoolcatcher.listener import Listener
from spoolcatcher.logger import Logger
from spoolcatcher.web import serve


def main():
    parser = argparse.ArgumentParser(description='SpoolCatcher - RAW Printer Emulator')
    parser.add_argument('--config', default='./config.yaml', 
                       help='Path to config file')
    args = parser.parse_args()
    
    try:
        config = Config.load(args.config)
    except Exception as e:
        print(f"Config error: {e}")
        return 1
    
    # Initialize logger
    logger = Logger(config)
    logger.infof("SpoolCatcher starting up...")
    
    # Create directories
    for subdir in ['raw', 'txt', 'json', 'tmp']:
        path = Path(config.paths.base) / config.paths.data / subdir
        path.mkdir(parents=True, exist_ok=True)
    
    # Initialize components
    writer = Writer(config)
    converter = Converter(config)
    normalizer = Normalizer()
    pipeline = Pipeline(config, converter, normalizer, writer)
    listener = Listener(config, pipeline, logger)
    
    # Start web server in background
    web_thread = threading.Thread(target=serve, args=(config, writer))
    web_thread.daemon = True
    web_thread.start()
    
    logger.infof(f"SpoolCatcher listening on {config.server.listen_addr} (RAW/9100) — UI {config.server.ui_addr}")
    
    try:
        listener.listen_and_serve()
    except Exception as e:
        logger.errorf(f"Listener error: {e}")
        return 1
    
    return 0


if __name__ == '__main__':
    exit(main())