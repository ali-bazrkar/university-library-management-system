package httpapi

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func StaticHandler(content fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		reqPath := path.Clean("/" + r.URL.Path)
		if reqPath == "/" {
			reqPath = "/index.html"
		}
		candidates := []string{
			strings.TrimPrefix(reqPath, "/"),
			strings.TrimPrefix(path.Join(reqPath, "index.html"), "/"),
		}
		var data []byte
		var name string
		var err error
		for _, c := range candidates {
			data, err = fs.ReadFile(content, c)
			if err == nil {
				name = c
				break
			}
		}
		if err != nil {
			if data404, e := fs.ReadFile(content, "404.html"); e == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(data404)
				return
			}
			if dataIdx, e := fs.ReadFile(content, "index.html"); e == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(dataIdx)
				return
			}
			http.NotFound(w, r)
			return
		}
		ctype := mime.TypeByExtension(path.Ext(name))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ctype)
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = io.Copy(w, strings.NewReader(string(data)))
	})
}
