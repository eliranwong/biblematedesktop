package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"BibleMateDesktop/internal/db"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func buildMediaMux(app *App) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		p := r.URL.Path
		switch {
		case strings.HasPrefix(p, "/ahb_audio/"):
			rel := strings.TrimPrefix(p, "/ahb_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "AHB", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/agnt_audio/"):
			rel := strings.TrimPrefix(p, "/agnt_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "AGNT", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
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
		case strings.HasPrefix(p, "/arlxx_audio/"):
			rel := strings.TrimPrefix(p, "/arlxx_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/arlxx_a_audio/"):
			rel := strings.TrimPrefix(p, "/arlxx_a_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX-a", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/lxx_audio/"):
			rel := strings.TrimPrefix(p, "/lxx_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/lxx_a_audio/"):
			rel := strings.TrimPrefix(p, "/lxx_a_audio/")
			fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX-a", "default", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return
			}
		case strings.HasPrefix(p, "/audio/"):
			rel := strings.TrimPrefix(p, "/audio/")
			parts := strings.SplitN(rel, "/", 2)
			if len(parts) == 2 {
				var base string
				if parts[0] == "AHB" || parts[0] == "AGNT" || parts[0] == "ARLXX" || parts[0] == "ARLXX-a" || parts[0] == "BHS5" || parts[0] == "OGNT" || parts[0] == "LXX" || parts[0] == "LXX-a" {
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
		case strings.HasPrefix(p, "/bookmedia/"):
			rel := strings.TrimPrefix(p, "/bookmedia/")
			if rel == "" || strings.Contains(rel, "..") {
				break
			}
			rel = filepath.Clean(filepath.FromSlash(rel))
			if rel == "." || strings.HasPrefix(rel, "..") {
				break
			}
			for _, base := range []string{
				filepath.Join(app.cfg.DataDir, "books"),
				filepath.Join(app.cfg.CustomDir, "books"),
			} {
				fp := filepath.Join(base, rel)
				if !strings.HasPrefix(fp, base+string(os.PathSeparator)) {
					continue
				}
				info, err := os.Stat(fp)
				if err == nil && !info.IsDir() {
					http.ServeFile(w, r, fp)
					return
				}
			}
		case strings.HasPrefix(p, "/print/"):
			token := strings.TrimPrefix(p, "/print/")
			if html, ok := app.getPrintHTML(token); ok {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte(html))
				return
			}
		case strings.HasPrefix(p, "/maptile/"):
			if app.serveMapTile(w, r) {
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
			if strings.HasPrefix(p, "/ahb_audio/") ||
				strings.HasPrefix(p, "/agnt_audio/") ||
				strings.HasPrefix(p, "/bhs5_audio/") ||
				strings.HasPrefix(p, "/ognt_audio/") ||
				strings.HasPrefix(p, "/arlxx_audio/") ||
				strings.HasPrefix(p, "/arlxx_a_audio/") ||
				strings.HasPrefix(p, "/lxx_audio/") ||
				strings.HasPrefix(p, "/lxx_a_audio/") ||
				strings.HasPrefix(p, "/audio/") ||
				strings.HasPrefix(p, "/podcast/") ||
				strings.HasPrefix(p, "/timelines/") ||
				strings.HasPrefix(p, "/bookmedia/") ||
				strings.HasPrefix(p, "/dbimage/") ||
				strings.HasPrefix(p, "/maptile/") {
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
	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		if q == "" {
			q = r.URL.Query().Get("q")
		}
		if strings.TrimSpace(q) == "" {
			http.Error(w, "query is required", http.StatusBadRequest)
			return
		}
		lang := r.URL.Query().Get("language")
		if lang == "" {
			lang = app.cfg.GetSettings().UiLanguage
		}
		body, err := json.Marshal(map[string]any{
			"query":   q,
			"custom":  app.cfg.IsCustomAuthorized(),
			"content": app.apiEngine.Execute(q, lang, app.cfg.IsCustomAuthorized()),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			q = r.URL.Query().Get("query")
		}
		lang := r.URL.Query().Get("language")
		if lang == "" {
			lang = app.cfg.GetSettings().UiLanguage
		}
		res := app.apiEngine.Execute(q, lang, app.cfg.IsCustomAuthorized())
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(res))
	})
	go func() {
		_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
	}()
}

// keepWailsMethods marks every exported App method reachable. The window
// calls them through reflection, and Go drops an uncalled method.
func keepWailsMethods() {
	typ := reflect.TypeOf((*App)(nil))
	for i := 0; i < typ.NumMethod(); i++ {
		_ = typ.Method(i).Func.Pointer()
	}
}

func main() {
	keepWailsMethods()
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
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.eliranwong.biblematedesktop",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.AcceptDeepLinkArgs(data.Args)
			},
		},
		Bind: []any{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Linux: &linux.Options{
			Icon:        appIcon,
			ProgramName: "BibleMateAI",
			// A missing Linux block disables the web view GPU. Keep that when the icon is set.
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarDefault(),
			OnUrlOpen: func(url string) {
				app.AcceptDeepLink(url)
			},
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
