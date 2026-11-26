package main

import (
	"embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"BibleMateDesktop/internal/db"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func buildMediaMux(app *App) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		p := r.URL.Path
		switch {
		case strings.HasPrefix(p, "/bhs5_audio/"):
			rel := strings.TrimPrefix(p, "/bhs5_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "BHS5", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/ognt_audio/"):
			rel := strings.TrimPrefix(p, "/ognt_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "OGNT", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/audio/"):
			rel := strings.TrimPrefix(p, "/audio/")
			parts := strings.SplitN(rel, "/", 2)
			if len(parts) == 2 {
				var base string
				if parts[0] == "BHS5" || parts[0] == "OGNT" {
					base = filepath.Join(app.cfg.DataDir, "audio", "bibles", parts[0], "default")
				} else {
					base = app.cfg.Audio[parts[0]]
					if base == "" {
						base = app.cfg.AudioCustom[parts[0]]
					}
				}
				if base != "" {
					fp := filepath.Join(base, filepath.FromSlash(parts[1]))
					if _, err := os.Stat(fp); err == nil {
						http.ServeFile(w, r, fp)
						return
					}
				}
			}
		case strings.HasPrefix(p, "/podcast/"):
			rel := strings.TrimPrefix(p, "/podcast/")
			parts := strings.SplitN(rel, "/", 2)
			if len(parts) == 2 {
				base := app.cfg.Podcasts[parts[0]]
				if base != "" {
					fp := filepath.Join(base, filepath.FromSlash(parts[1]))
					if _, err := os.Stat(fp); err == nil {
						http.ServeFile(w, r, fp)
						return
					}
				}
			}
		case strings.HasPrefix(p, "/timelines/"):
			rel := strings.TrimPrefix(p, "/timelines/")
			fp := filepath.Join(app.cfg.DataDir, "books", "Timelines", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/dbimage/"):
			rel := strings.TrimPrefix(p, "/dbimage/")
			parts := strings.SplitN(rel, "/", 2)
			if len(parts) == 2 {
				imgDB := filepath.Join(app.cfg.DataDir, "images.sqlite")
				if blob, err := db.FetchImageBlob(imgDB, parts[0], parts[1]); err == nil && len(blob) > 0 {
					w.Header().Set("Content-Type", http.DetectContentType(blob))
					_, _ = w.Write(blob)
					return
				}
			}
		}
		http.NotFound(w, r)
	})
}

func startLocalMediaServer(app *App) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	app.mediaBaseURL = fmt.Sprintf("http://%s", ln.Addr().String())
	go func() {
		_ = http.Serve(ln, buildMediaMux(app))
	}()
}

func newMediaMiddleware(app *App) assetserver.Middleware {
	media := buildMediaMux(app)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			if strings.HasPrefix(p, "/bhs5_audio/") ||
				strings.HasPrefix(p, "/ognt_audio/") ||
				strings.HasPrefix(p, "/audio/") ||
				strings.HasPrefix(p, "/podcast/") ||
				strings.HasPrefix(p, "/timelines/") ||
				strings.HasPrefix(p, "/dbimage/") {
				media.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func startOptionalHTTPAPI(app *App) {
	s := app.cfg.GetSettings()
	if !s.EnableLocalHTTPAPI {
		return
	}
	port := s.HTTPPort
	if port <= 0 {
		port = 33355
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			q = r.URL.Query().Get("query")
		}
		res := app.ExecuteAPIQuery(q)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(res))
	})
	go func() {
		_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
	}()
}

func main() {
	app := NewApp()
	startLocalMediaServer(app)
	startOptionalHTTPAPI(app)

	err := wails.Run(&options.App{
		Title:     "BibleMate AI Desktop",
		Width:     1380,
		Height:    880,
		MinWidth:  800,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: newMediaMiddleware(app),
		},
		BackgroundColour: &options.RGBA{R: 18, G: 18, B: 18, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []any{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarDefault(),
			About: &mac.AboutInfo{
				Title:   "BibleMate AI Desktop",
				Message: "Automate Your Bible Study — © 2025-2026 Eliran Wong",
			},
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
