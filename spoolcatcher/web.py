import os
import json
from pathlib import Path
from flask import Flask, jsonify, render_template_string
from .config import Config
from .storage import Writer


def create_app(config: Config, writer: Writer) -> Flask:
    app = Flask(__name__)
    
    @app.route('/api/jobs')
    def api_jobs():
        base_path = Path(writer.base()) / config.paths.data
        
        def scan_dir(subdir: str):
            dir_path = base_path / subdir
            items = []
            if dir_path.exists():
                for file_path in dir_path.iterdir():
                    if file_path.is_file():
                        stat = file_path.stat()
                        items.append({
                            "name": file_path.name,
                            "size": stat.st_size
                        })
            return items
        
        return jsonify({
            "raw": scan_dir("raw"),
            "txt": scan_dir("txt")
        })
    
    @app.route('/')
    def index():
        html = '''<!doctype html>
<html>
<head>
    <meta charset="utf-8">
    <title>SpoolCatcher</title>
</head>
<body style="font-family:system-ui,Arial,sans-serif;max-width:900px;margin:32px auto;">
    <h1>SpoolCatcher</h1>
    <p>Trabajos capturados (refresca la página tras imprimir).</p>
    <pre id="out">Cargando...</pre>
    <script>
    fetch('/api/jobs')
        .then(r => r.json())
        .then(d => {
            document.getElementById('out').textContent = JSON.stringify(d, null, 2);
        });
    </script>
</body>
</html>'''
        return html
    
    return app


def serve(config: Config, writer: Writer):
    app = create_app(config, writer)
    host, port = config.server.ui_addr.split(':')
    host = host or '0.0.0.0'
    port = int(port)
    app.run(host=host, port=port, debug=False, threaded=True)