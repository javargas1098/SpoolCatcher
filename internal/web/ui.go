package web

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/plexa/spoolcatcher/internal/config"
	"github.com/plexa/spoolcatcher/internal/logging"
	"github.com/plexa/spoolcatcher/internal/storage"
)

type jobItem struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type listing struct {
	Raw []jobItem `json:"raw"`
	Txt []jobItem `json:"txt"`
}

func Serve(cfg *config.Config, log *logging.Logger, w *storage.Writer) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/jobs", func(rw http.ResponseWriter, r *http.Request) {
		base := filepath.Join(w.Base(), cfg.Paths.Data)
		ls := listing{}
		walk := func(dir string) []jobItem {
			var items []jobItem
			filepath.WalkDir(filepath.Join(base, dir), func(path string, d fs.DirEntry, err error) error {
				if err != nil || d == nil || d.IsDir() {
					return nil
				}
				fi, _ := os.Stat(path)
				items = append(items, jobItem{Name: filepath.Base(path), Size: fi.Size()})
				return nil
			})
			return items
		}
		ls.Raw = walk("raw")
		ls.Txt = walk("txt")
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(ls)
	})

	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(rw, `<!doctype html><html><head><meta charset="utf-8"><title>SpoolCatcher</title></head>
<body style="font-family:system-ui,Arial,sans-serif;max-width:900px;margin:32px auto;">
<h1>SpoolCatcher</h1>
<p>Trabajos capturados (refresca la página tras imprimir).</p>
<pre id="out">Cargando...</pre>
<script>
fetch('/api/jobs').then(r=>r.json()).then(d=>{
document.getElementById('out').textContent = JSON.stringify(d,null,2)
})
</script>
</body></html>`)
	})

	go func() {
		if err := http.ListenAndServe(cfg.Server.UIAddr, mux); err != nil {
			log.Errorf("ui: %v", err)
		}
	}()
}
