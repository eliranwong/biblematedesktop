package ai

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// AgentBackend is one signed-in CLI the Agents panel can run.
type AgentBackend struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

// AgentPersona is a heading from the workspace agents file.
type AgentPersona struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AgentCatalog is the persona and skill lists for one CLI's workspace folder.
type AgentCatalog struct {
	Backend  string         `json:"backend"`
	Personas []AgentPersona `json:"personas"`
	Skills   []string       `json:"skills"`
}

// AgentBackends reports the four CLIs, in a stable order. A backend is available
// when its executable is on PATH or under ~/.local/bin. The Gemini API-key
// workspace is intentionally absent.
func AgentBackends() []AgentBackend {
	specs := []AgentBackend{
		{ID: "agy", Label: "Antigravity"},
		{ID: "claude", Label: "Claude Code"},
		{ID: "grok", Label: "Grok"},
		{ID: "codex", Label: "Codex"},
	}
	for i := range specs {
		specs[i].Available = LookupCLI(specs[i].ID) != ""
	}
	return specs
}

// AvailableWorkspaceBackends keeps the older map shape: installed CLI id to label.
func AvailableWorkspaceBackends(string) map[string]string {
	out := map[string]string{}
	for _, b := range AgentBackends() {
		if b.Available {
			out[b.ID] = b.Label
		}
	}
	return out
}

// cliSearchDirs are the places a GUI app must look because it does not inherit
// a login shell's PATH. Order prefers the newest nvm Node install last so a
// name on PATH still wins in LookupCLI.
func cliSearchDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	home, err := os.UserHomeDir()
	if err != nil {
		return dirs
	}
	dirs = append([]string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".grok", "bin"),
	}, dirs...)
	nvm := filepath.Join(home, ".nvm", "versions", "node")
	entries, err := os.ReadDir(nvm)
	if err != nil {
		return dirs
	}
	var versions []string
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}
	sort.Strings(versions)
	if len(versions) > 0 {
		dirs = append(dirs, filepath.Join(nvm, versions[len(versions)-1], "bin"))
	}
	return dirs
}

// LookupCLI finds a signed-in agent executable.
func LookupCLI(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, dir := range cliSearchDirs() {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

// agentCommandEnv adds the CLI install folders to PATH so a GUI-launched
// process can still find node and the agent tools.
func agentCommandEnv() []string {
	path := os.Getenv("PATH")
	var prefix []string
	seen := map[string]bool{}
	for _, dir := range cliSearchDirs() {
		if seen[dir] {
			continue
		}
		seen[dir] = true
		prefix = append(prefix, dir)
	}
	joined := strings.Join(prefix, string(os.PathListSeparator)) + string(os.PathListSeparator) + path
	env := os.Environ()
	for i, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			env[i] = "PATH=" + joined
			return env
		}
	}
	return append(env, "PATH="+joined)
}

// NormalizeBackend accepts the four CLI ids. Anything else, including the
// Gemini API-key backend, is rejected.
func NormalizeBackend(backend string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case "", "agy", "antigravity":
		return "agy", nil
	case "claude":
		return "claude", nil
	case "grok":
		return "grok", nil
	case "codex":
		return "codex", nil
	default:
		return "", fmt.Errorf("unknown agent backend %q", backend)
	}
}

func backendLabel(id string) string {
	for _, b := range AgentBackends() {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}

func agentFolder(backend string) string {
	switch backend {
	case "claude":
		return ".claude"
	case "grok":
		return ".grok"
	case "codex":
		return ".codex"
	default:
		return ".agents"
	}
}

// LoadAgentCatalog reads personas and skills from the backend's workspace folder.
func LoadAgentCatalog(workspace, backend string) AgentCatalog {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	root := filepath.Join(workspace, folder)
	return AgentCatalog{
		Backend:  id,
		Personas: ParsePersonas(filepath.Join(root, "agents.md")),
		Skills:   listSkills(filepath.Join(root, "skills")),
	}
}

// ParsePersonas reads level-2 headings from an agents file. Auto is always first.
func ParsePersonas(path string) []AgentPersona {
	personas := []AgentPersona{{
		Name:        "Auto",
		Description: "Choose the persona that fits the task.",
	}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return personas
	}
	sections := strings.Split("\n"+string(raw), "\n## ")
	for _, sec := range sections {
		sec = strings.TrimSpace(sec)
		if sec == "" {
			continue
		}
		lines := strings.Split(sec, "\n")
		title := strings.TrimSpace(strings.SplitN(lines[0], "---", 2)[0])
		if title == "" || strings.HasPrefix(title, "#") {
			continue
		}
		var desc []string
		for _, line := range lines[1:] {
			if strings.HasPrefix(line, "###") || strings.TrimSpace(line) == "---" {
				break
			}
			desc = append(desc, line)
		}
		personas = append(personas, AgentPersona{
			Name:        title,
			Description: strings.TrimSpace(strings.Join(desc, "\n")),
		})
	}
	return personas
}

func listSkills(dir string) []string {
	skills := []string{"Auto"}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return skills
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return append(skills, names...)
}

func personaDescription(path, name string) string {
	for _, persona := range ParsePersonas(path) {
		if persona.Name == name {
			return persona.Description
		}
	}
	return ""
}

// ComposeAgentPrompt turns the user's text, plus an optional persona and skill,
// into the prompt handed to the CLI. Quoted passages stay in the user text.
func ComposeAgentPrompt(workspace, backend, persona, skill, user string) string {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	var b strings.Builder
	b.WriteString("You are BibleMate Agents, working in the BibleMate workspace. ")
	b.WriteString("Follow " + folder + "/agents.md and the skills under " + folder + "/skills/. ")
	b.WriteString("When a passage is quoted below, treat that quotation as the text the user is looking at. ")
	b.WriteString("Retrieve any other scripture you cite with the local bible skill instead of quoting it from memory.\n")
	if persona != "" && !strings.EqualFold(persona, "Auto") {
		b.WriteString("\nAdopt this persona: " + persona + "\n")
		if desc := personaDescription(filepath.Join(workspace, folder, "agents.md"), persona); desc != "" {
			b.WriteString(desc)
			b.WriteString("\n")
		}
	}
	if skill != "" && !strings.EqualFold(skill, "Auto") {
		b.WriteString("\nUse the skill `" + skill + "`. Read `" + folder + "/skills/" + skill + "/SKILL.md` and follow it before you answer.\n")
	}
	b.WriteString("\n")
	b.WriteString(user)
	return b.String()
}

// PlanWorkspaceLaunch builds the CLI arguments used by the web workspace apps.
// Grok reads the prompt from promptFile. Codex reads it from stdin.
// The returned stdin is empty unless the backend is Codex.
func PlanWorkspaceLaunch(backend, workspace, prompt, session, promptFile string) (args []string, stdin string, err error) {
	id, err := NormalizeBackend(backend)
	if err != nil {
		return nil, "", err
	}
	switch id {
	case "claude":
		args = []string{
			"-p",
			"--verbose",
			"--output-format", "stream-json",
			"--include-partial-messages",
			"--permission-mode", "bypassPermissions",
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
		args = append(args, "--", prompt)
	case "grok":
		if promptFile == "" {
			return nil, "", fmt.Errorf("grok prompt file is missing")
		}
		args = []string{
			"--prompt-file", promptFile,
			"--cwd", workspace,
			"--output-format", "streaming-json",
			"--include-partial-messages",
			"--always-approve",
			"--no-auto-update",
			"--no-plan",
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
	case "codex":
		args = []string{"-C", workspace, "-s", "danger-full-access", "-a", "never", "--search"}
		if session != "" {
			args = append(args, "exec", "resume", "--skip-git-repo-check", "--trust", "--json", session, "-")
		} else {
			args = append(args, "exec", "--skip-git-repo-check", "--trust", "--json", "-")
		}
		stdin = prompt
	default:
		args = []string{
			"-p", prompt,
			"--output-format", "stream-json",
			"--dangerously-skip-permissions",
			"--disable-slash-commands",
		}
		if session != "" {
			args = append(args, "--conversation", session)
		}
	}
	return args, stdin, nil
}

func sessionIDFromEvent(obj map[string]any) string {
	for _, key := range []string{"session_id", "sessionId", "conversation_id", "conversationId", "thread_id"} {
		if s, ok := obj[key].(string); ok && s != "" {
			return s
		}
	}
	return ""
}
