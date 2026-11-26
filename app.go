package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"BibleMateDesktop/internal/ai"
	"BibleMateDesktop/internal/ai/mcp_tools"
	"BibleMateDesktop/internal/api"
	"BibleMateDesktop/internal/config"
	"BibleMateDesktop/internal/db"
	"BibleMateDesktop/internal/export"
	"BibleMateDesktop/internal/i18n"
	"BibleMateDesktop/internal/notes"
	"BibleMateDesktop/internal/parser"
	"BibleMateDesktop/internal/staticdata"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	cfg          *config.Manager
	apiEngine    *api.Engine
	notes        *notes.Store
	aiClient     *ai.Client
	mediaBaseURL string
}

func NewApp() *App {
	cfg := config.NewManager()
	return &App{
		cfg:       cfg,
		apiEngine: api.NewEngine(cfg),
		notes:     notes.NewStore(cfg.NotesDir),
		aiClient:  ai.NewClient(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	a.aiClient.Cancel()
	db.CloseAll()
}

// --- Settings & Resources ---

func (a *App) GetMediaBaseURL() string {
	return a.mediaBaseURL
}

func (a *App) GetSettings() config.UserSettings {
	return a.cfg.GetSettings()
}

func (a *App) SaveSettings(s config.UserSettings) error {
	err := a.cfg.SaveSettings(s)
	a.cfg.ScanResources()
	return err
}

func (a *App) RescanResources() map[string]any {
	a.cfg.ScanResources()
	return a.GetResources()
}

func (a *App) GetResources() map[string]any {
	custom := a.cfg.IsCustomAuthorized()
	bibles := a.cfg.GetBibleVersionList(custom)
	bibleNames := make(map[string]string, len(bibles))
	for _, b := range bibles {
		bibleNames[b] = a.cfg.GetBibleVersionName(b, custom)
	}
	comms := a.cfg.GetCommentaryList(custom)
	commNames := make(map[string]string, len(comms))
	for _, c := range comms {
		commNames[c] = a.cfg.GetCommentaryName(c, custom)
	}
	booksMap := a.cfg.DiscoverBooks(custom)
	bookNames := make([]string, 0, len(booksMap))
	for k := range booksMap {
		bookNames = append(bookNames, k)
	}
	sort.Slice(bookNames, func(i, j int) bool {
		return strings.ToLower(bookNames[i]) < strings.ToLower(bookNames[j])
	})

	audioList := make([]string, 0, len(a.cfg.Audio))
	for k := range a.cfg.Audio {
		audioList = append(audioList, k)
	}
	sort.Strings(audioList)

	podcastList := make([]string, 0, len(a.cfg.Podcasts))
	for k := range a.cfg.Podcasts {
		podcastList = append(podcastList, k)
	}
	sort.Strings(podcastList)

	return map[string]any{
		"bibles":           bibles,
		"bible_names":      bibleNames,
		"clauses":          a.cfg.GetClauseVersionList(custom),
		"commentaries":     comms,
		"commentary_names": commNames,
		"lexicons":         a.cfg.GetLexiconList(custom),
		"books":            bookNames,
		"topics":           config.Topics,
		"dictionaries":     config.Dictionaries,
		"encyclopedias":    config.Encyclopedias,
		"audio":            audioList,
		"podcasts":         podcastList,
		"data_dir":         a.cfg.DataDir,
		"data_available":   len(bibles) > 5,
	}
}

func (a *App) GetTranslations() i18n.TranslationBundle {
	return i18n.Bundle()
}

func (a *App) GetHighlightPalette() map[string]config.HighlightStyle {
	return config.HighlightPalette
}

func (a *App) GetBooksData() parser.BooksData {
	return parser.GetBooksData()
}

// --- Bible Reading & Search ---

func (a *App) GetBibleChapterHTML(bible string, b, c int) string {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	var dbPath string
	switch bible {
	case "ORB", "OIB", "OPB", "ODB", "OLB":
		dbPath = a.cfg.GetOriginalDBPath(bible)
	default:
		dbPath = a.cfg.GetBiblePath(bible, custom)
	}
	if dbPath == "" {
		return ""
	}
	content, err := db.GetBibleChapter(dbPath, b, c)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	if bible == "ODB" && strings.Contains(content, "<trans></trans>") {
		clauseMod := s.OdbOtTrans
		if b >= 40 {
			clauseMod = s.OdbNtTrans
		}
		if clausePath := a.cfg.GetClausePath(clauseMod, custom); clausePath != "" {
			content = db.InjectOriginalDiscourseClauses(content, clausePath, b, c)
		}
	}
	if bible == "OPB" && strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		t1Mod, t2Mod := s.OpbOtTrans1, s.OpbOtTrans2
		if b >= 40 {
			t1Mod, t2Mod = s.OpbNtTrans1, s.OpbNtTrans2
		}
		p1 := a.cfg.GetClausePath(t1Mod, custom)
		p2 := a.cfg.GetClausePath(t2Mod, custom)
		content = db.InjectOriginalParallelClauses(content, p1, p2, b, c)
	}
	content = parser.AddBibleWordTooltips(content, bible)

	palette := map[string][2]string{}
	for k, v := range config.HighlightPalette {
		palette[k] = [2]string{v.Light, v.Dark}
	}
	content = parser.ApplyVerseHighlightsHTML(content, b, c, s.VerseHighlights, s.DarkMode, palette)
	return content
}

func (a *App) GetBibleChapterVerses(bible string, b, c int) []db.VerseRow {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	if dbPath == "" {
		return nil
	}
	verses, _ := db.GetBibleChapterVerses(dbPath, b, c)
	return verses
}

func (a *App) GetBibleBookList(bible string) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	books, _ := db.GetBibleBookList(dbPath)
	return books
}

func (a *App) GetBibleChapterList(bible string, b int) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	chaps, _ := db.GetBibleChapterList(dbPath, b)
	return chaps
}

func (a *App) GetBibleVerseList(bible string, b, c int) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	verses, _ := db.GetBibleVerseList(dbPath, b, c)
	return verses
}

func (a *App) SearchBible(query string, bibles []string, bookFilter []int, mode int, caseSensitive bool) db.BibleSearchResponse {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	var paths []string
	for _, b := range bibles {
		if p := a.cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		if p := a.cfg.GetBiblePath(s.PrimaryBible, custom); p != "" {
			paths = append(paths, p)
		}
	}
	res := db.SearchBibleContent(query, paths, bookFilter, mode, s.TopSimilarVerses, caseSensitive, s.VersesLimit, s.UiLanguage, true, filepath.Join(a.cfg.DataDir, "vectors", "bible.db"), nil)
	for i := range res.Results {
		res.Results[i].Content = parser.AddBibleWordTooltips(res.Results[i].Content, res.Results[i].Bible)
	}
	return res
}

// --- Tooltips ---

func (a *App) GetTooltipData(word string) *db.TooltipData {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	hebPath := a.cfg.GetLexiconPath(s.HebrewLexicon, custom)
	grkPath := a.cfg.GetLexiconPath(s.GreekLexicon, custom)
	morphDB := a.cfg.ResolveDB("morphology.sqlite", custom)

	var bnPath string
	if strings.HasPrefix(word, "bn,") {
		parts := strings.SplitN(word, ",", 6)
		if len(parts) >= 2 {
			bnPath = a.cfg.GetBiblePath(parts[1], custom)
		}
	}
	avail := map[string]bool{}
	for _, l := range a.cfg.GetLexiconList(custom) {
		avail[l] = true
	}
	td := db.GetTooltipData(word, hebPath, grkPath, s.HebrewLexicon, s.GreekLexicon, morphDB, bnPath, avail)
	if td != nil && a.mediaBaseURL != "" {
		td.Description = strings.ReplaceAll(td.Description, `src="/bhs5_audio/`, fmt.Sprintf(`src="%s/bhs5_audio/`, a.mediaBaseURL))
		td.Description = strings.ReplaceAll(td.Description, `src="/ognt_audio/`, fmt.Sprintf(`src="%s/ognt_audio/`, a.mediaBaseURL))
	}
	return td
}

// --- Study Tools & Reference Search ---

func (a *App) GetCommentary(module string, b, c, v int) string {
	s := a.cfg.GetSettings()
	dbPath := a.cfg.GetCommentaryPath(module, a.cfg.IsCustomAuthorized())
	if dbPath == "" {
		return ""
	}
	return db.FetchCommentary(dbPath, b, c, v, s.UiLanguage)
}

func (a *App) GetMorphology(b, c, v int) []db.MorphWord {
	morphDB := a.cfg.ResolveDB("morphology.sqlite", a.cfg.IsCustomAuthorized())
	return db.FetchMorphology(morphDB, b, c, v)
}

func (a *App) GetXrefs(bible string, b, c, v int) map[string]any {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	xrefDB := filepath.Join(a.cfg.DataDir, "cross-reference.sqlite")
	raw := db.FetchXrefs(xrefDB, b, c, v)
	if raw == "" {
		return map[string]any{"raw": "", "verses": []db.SearchVerseResult{}}
	}
	dbPath := a.cfg.GetBiblePath(bible, custom)
	res := db.SearchBibleContent(raw, []string{dbPath}, nil, 1, 20, false, s.VersesLimit, s.UiLanguage, true, "", nil)
	return map[string]any{"raw": raw, "verses": res.Results}
}

func (a *App) GetTSKE(b, c, v int) string {
	s := a.cfg.GetSettings()
	xrefDB := filepath.Join(a.cfg.DataDir, "cross-reference.sqlite")
	raw := db.FetchTSKE(xrefDB, b, c, v)
	return parser.NewVerseParser(s.UiLanguage).ParseText(raw)
}

func (a *App) GetLexiconEntry(lexicon, topic string) string {
	p := a.cfg.GetLexiconPath(lexicon, a.cfg.IsCustomAuthorized())
	return db.FetchLexiconEntry(p, topic)
}

func (a *App) SearchLexiconTopics(lexicon, query string) []string {
	p := a.cfg.GetLexiconPath(lexicon, a.cfg.IsCustomAuthorized())
	return db.SearchLexiconTopics(p, query, 100)
}

func (a *App) GetCollectionList(table, query string) []db.CollectionEntry {
	collDB := filepath.Join(a.cfg.DataDir, "collections3.sqlite")
	return db.FetchCollectionList(collDB, table, query)
}

func (a *App) GetDictionaryEntry(path string) string {
	return db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "dictionary.data"), "Dictionary", path)
}

func (a *App) SearchDictionary(query string) []string {
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "dictionary.data"), "Dictionary", query, 150)
}

func (a *App) GetEncyclopediaEntry(table, path string) string {
	return db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "encyclopedia.data"), table, path)
}

func (a *App) SearchEncyclopedia(table, query string) []string {
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "encyclopedia.data"), table, query, 150)
}

func (a *App) GetEXLBEntry(table, path string) string {
	s := a.cfg.GetSettings()
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		table += "_" + s.UiLanguage
	}
	return db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "exlb3.data"), table, path)
}

func (a *App) SearchEXLB(table, query string) []string {
	s := a.cfg.GetSettings()
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		table += "_" + s.UiLanguage
	}
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "exlb3.data"), table, query, 150)
}

func (a *App) GetLocations() map[string]staticdata.LocationTuple {
	s := a.cfg.GetSettings()
	sd := staticdata.Get()
	switch s.UiLanguage {
	case "tc":
		return sd.BibleLocationsTC
	case "sc":
		return sd.BibleLocationsSC
	default:
		return sd.BibleLocations
	}
}

func (a *App) GetBibleNames(query string) map[string]string {
	sd := staticdata.Get()
	out := map[string]string{}
	lq := strings.ToLower(strings.TrimSpace(query))
	count := 0
	for k, v := range sd.BibleNames {
		if lq == "" || strings.Contains(strings.ToLower(k), lq) || strings.Contains(strings.ToLower(v), lq) {
			out[k] = v
			count++
			if count >= 200 {
				break
			}
		}
	}
	return out
}

func (a *App) GetPeopleRelationships(query string) []db.PeopleRelation {
	s := a.cfg.GetSettings()
	return db.FetchPeopleRelationships(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), query, s.UiLanguage)
}

func (a *App) GetIndexes(b, c, v int) map[string]string {
	s := a.cfg.GetSettings()
	return db.FetchIndexes(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), b, c, v, s.UiLanguage)
}

func (a *App) GetBookAnalysis(b int) []string {
	s := a.cfg.GetSettings()
	fn := "book_analysis.data"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		fn = fmt.Sprintf("book_analysis_%s.data", s.UiLanguage)
	}
	return db.FetchBookAnalysis(filepath.Join(a.cfg.DataDir, "data", fn), b)
}

func (a *App) GetChapterSummary(b, c int) string {
	s := a.cfg.GetSettings()
	fn := "chapter_summary.data"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		fn = fmt.Sprintf("chapter_summary_%s.data", s.UiLanguage)
	}
	return db.FetchChapterSummary(filepath.Join(a.cfg.DataDir, "data", fn), b, c)
}

func (a *App) GetBookChapters(bookName string) []string {
	books := a.cfg.DiscoverBooks(a.cfg.IsCustomAuthorized())
	p := books[bookName]
	if p == "" {
		return nil
	}
	return db.FetchBookChapters(p)
}

func (a *App) GetBookContent(bookName, chapter string) string {
	books := a.cfg.DiscoverBooks(a.cfg.IsCustomAuthorized())
	p := books[bookName]
	if p == "" {
		return ""
	}
	return db.FetchBookContent(p, chapter)
}

func (a *App) GetChronology(query string) []staticdata.BibleEvent {
	all := staticdata.Get().BibleEvents
	if strings.TrimSpace(query) == "" {
		return all
	}
	lq := strings.ToLower(query)
	var out []staticdata.BibleEvent
	for _, ev := range all {
		if strings.Contains(strings.ToLower(ev.Year), lq) ||
			strings.Contains(strings.ToLower(ev.Event), lq) ||
			strings.Contains(strings.ToLower(ev.Reference), lq) {
			out = append(out, ev)
		}
	}
	return out
}

func (a *App) GetTimelines() map[string][]string {
	return staticdata.Get().BibleTimelines
}

func (a *App) GetReadingPlan() map[string][]string {
	return staticdata.Get().Readings
}

type AudioTrack struct {
	Verse int    `json:"verse"`
	Label string `json:"label"`
	Text  string `json:"text"`
	URL   string `json:"url"`
}

func (a *App) GetAudioFiles(version string, b, c int) []AudioTrack {
	if version == "ORB" || version == "OIB" || version == "OPB" || version == "ODB" || version == "OLB" || version == "OHGB" || version == "OHGBi" {
		if b < 40 {
			version = "BHS5"
		} else {
			version = "OGNT"
		}
	}
	var dir string
	if version == "BHS5" || version == "OGNT" {
		dir = filepath.Join(a.cfg.DataDir, "audio", "bibles", version, "default")
	} else {
		dir = a.cfg.Audio[version]
		if dir == "" {
			dir = a.cfg.AudioCustom[version]
		}
	}
	if dir == "" {
		return nil
	}
	bookDir := filepath.Join(dir, fmt.Sprintf("%d_%d", b, c))
	entries, err := os.ReadDir(bookDir)
	if err != nil {
		return nil
	}
	verseTexts := map[int]string{}
	if biblePath := a.cfg.GetBiblePath(version, a.cfg.IsCustomAuthorized()); biblePath != "" {
		if rows, err := db.GetBibleChapterVerses(biblePath, b, c); err == nil {
			for _, r := range rows {
				verseTexts[r.Verse] = parser.AddBibleWordTooltips(r.Text, version)
			}
		}
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".mp3") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	var out []AudioTrack
	for idx, fn := range files {
		out = append(out, AudioTrack{
			Verse: idx + 1,
			Label: fn,
			Text:  verseTexts[idx+1],
			URL:   fmt.Sprintf("%s/audio/%s/%d_%d/%s", a.mediaBaseURL, version, b, c, fn),
		})
	}
	return out
}

func (a *App) GetPodcastFilesByBook(b int) []AudioTrack {
	prefix := fmt.Sprintf("%02d_", b)
	var folder string
	var dir string
	for k, v := range a.cfg.Podcasts {
		if strings.HasPrefix(k, prefix) || strings.HasPrefix(k, fmt.Sprintf("%d_", b)) {
			folder = k
			dir = v
			break
		}
	}
	if dir == "" {
		return nil
	}
	var files []string
	if m3u, err := filepath.Glob(filepath.Join(dir, "*.m3u")); err == nil && len(m3u) > 0 {
		if raw, err := os.ReadFile(m3u[0]); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					files = append(files, line)
				}
			}
		}
	}
	if len(files) == 0 {
		if entries, err := os.ReadDir(dir); err == nil {
			for _, e := range entries {
				lower := strings.ToLower(e.Name())
				if !e.IsDir() && (strings.HasSuffix(lower, ".mp3") || strings.HasSuffix(lower, ".m4a") || strings.HasSuffix(lower, ".wav")) {
					files = append(files, e.Name())
				}
			}
			sort.Strings(files)
		}
	}
	var out []AudioTrack
	for idx, fn := range files {
		out = append(out, AudioTrack{
			Verse: idx + 1,
			Label: strings.TrimSuffix(strings.ReplaceAll(fn, "_", " "), filepath.Ext(fn)),
			URL:   fmt.Sprintf("%s/podcast/%s/%s", a.mediaBaseURL, folder, fn),
		})
	}
	return out
}

// --- API Query Engine ---

func (a *App) ExecuteAPIQuery(query string) string {
	s := a.cfg.GetSettings()
	return a.apiEngine.Execute(query, s.UiLanguage, a.cfg.IsCustomAuthorized())
}

// --- Notes & Notepad ---

func (a *App) GetNote(b, c, v int) string {
	return a.notes.GetNote(b, c, v)
}

func (a *App) SaveNote(b, c, v int, content string) error {
	return a.notes.SaveNote(b, c, v, content)
}

func (a *App) GetChapterNotesVerses(b, c int) []string {
	return a.notes.GetChapterNotesVerses(b, c)
}

func (a *App) HasBookNote(b int) bool {
	return a.notes.HasBookNote(b)
}

func (a *App) GetNotepad() string {
	return a.notes.GetNotepad()
}

func (a *App) SaveNotepad(content string) error {
	return a.notes.SaveNotepad(content)
}

func (a *App) ListAllNotes() []string {
	return a.notes.ListAllNotes()
}

// --- Native File Export ---

func (a *App) ExportTXT(defaultName, content string) (string, error) {
	if !strings.HasSuffix(defaultName, ".txt") {
		defaultName += ".txt"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters:         []runtime.FileFilter{{DisplayName: "Text Files (*.txt)", Pattern: "*.txt"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, export.SaveTXT(path, content)
}

func (a *App) ExportDOCX(defaultName, content string) (string, error) {
	if !strings.HasSuffix(defaultName, ".docx") {
		defaultName += ".docx"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters:         []runtime.FileFilter{{DisplayName: "Word Document (*.docx)", Pattern: "*.docx"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, export.SaveDOCX(path, content)
}

func (a *App) ExportXLSX(defaultName string, headers []string, rows [][]string, sheetName string) (string, error) {
	if !strings.HasSuffix(defaultName, ".xlsx") {
		defaultName += ".xlsx"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters:         []runtime.FileFilter{{DisplayName: "Excel Workbook (*.xlsx)", Pattern: "*.xlsx"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, export.SaveXLSX(path, headers, rows, sheetName)
}

// --- AI & MCP Tools ---

func (a *App) GetMCPTools() *mcp_tools.Data {
	return mcp_tools.Get()
}

func (a *App) StreamAIChat(streamID string, messages []ai.Message) (string, error) {
	s := a.cfg.GetSettings()
	req := ai.StreamRequest{
		Backend:     s.AiBackend,
		Model:       s.AiModel,
		Endpoint:    s.ApiEndpoint,
		APIKey:      s.ApiKey,
		Messages:    messages,
		MaxTokens:   s.MaxTokens,
		Temperature: s.Temperature,
	}
	full, err := a.aiClient.StreamChat(a.ctx, req, func(chunk string) {
		runtime.EventsEmit(a.ctx, "ai:chunk", map[string]string{
			"id":    streamID,
			"chunk": chunk,
		})
	})
	runtime.EventsEmit(a.ctx, "ai:done", map[string]any{
		"id":    streamID,
		"error": fmt.Sprintf("%v", err),
	})
	return full, err
}

func (a *App) CancelAIChat() {
	a.aiClient.Cancel()
}

func (a *App) GetWorkspaceBackends() map[string]string {
	return ai.AvailableWorkspaceBackends(a.cfg.UserDir)
}

func (a *App) StreamWorkspacePrompt(streamID, backend, prompt string) error {
	err := a.aiClient.StreamWorkspaceCLI(a.ctx, a.cfg.UserDir, backend, prompt, func(kind, content string) {
		runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{
			"id":      streamID,
			"kind":    kind,
			"content": content,
		})
	})
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{
		"id":      streamID,
		"kind":    "done",
		"content": errStr,
	})
	return err
}

func (a *App) OpenExternalURL(url string) {
	runtime.BrowserOpenURL(a.ctx, url)
}
