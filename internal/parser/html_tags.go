package parser

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"BibleMateDesktop/internal/staticdata"
)

var (
	tagWordRe       = regexp.MustCompile(`<(heb|grk|en|zh)\s+id="([^"]*)"([^>]*)>`)
	classAttrRe     = regexp.MustCompile(`\bclass="([^"]*)"`)
	bnSingleRe      = regexp.MustCompile(`<ref onclick='bn\(([0-9]+?),[ ]*?([0-9]+?),[ ]*?([0-9]+?),[ ]*?"(.*?)"\)'>`)
	bnDoubleRe      = regexp.MustCompile(`<ref onclick="bn\(([0-9]+?),[ ]*?([0-9]+?),[ ]*?([0-9]+?),[ ]*?'(.*?)'\)">`)
	lexSingleRe     = regexp.MustCompile(`<ref onclick='lex\("(.*?)"\)'>`)
	lexDoubleRe     = regexp.MustCompile(`<ref onclick="lex\('(.*?)'\)">`)
	stripTagsRe     = regexp.MustCompile(`<[^<>]*?>`)
	brSpaceRe       = regexp.MustCompile(`<br\s*/?>`)
	blockCloseRe    = regexp.MustCompile(`</(?:p|div|h[1-6]|li|tr|hr)>`)
	multiSpaceRe    = regexp.MustCompile(`[ \t]+`)
	multiNewlineRe  = regexp.MustCompile(`\n{3,}`)
)

// AddBibleWordTooltips attaches tooltip-word attributes to tagged words, Strong's numbers, and study notes.
func AddBibleWordTooltips(content, version string) string {
	if content == "" {
		return ""
	}
	content = strings.ReplaceAll(content, "<br<", "<br><")
	content = strings.ReplaceAll(content, "<heb> </heb>", "<heb>&nbsp;</heb>")
	content = tagWordRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := tagWordRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		tag, id, rest := sub[1], sub[2], sub[3]
		if classAttrRe.MatchString(rest) {
			rest = classAttrRe.ReplaceAllString(rest, `class="tooltip-word $1"`)
		} else {
			rest = ` class="tooltip-word"` + rest
		}
		return fmt.Sprintf(`<%s id="%s" data-word="%s"%s>`, tag, id, id, rest)
	})

	if strings.Contains(content, "<ref onclick='bn(") {
		content = bnSingleRe.ReplaceAllString(content, fmt.Sprintf(`<ref data-word="bn,%s,$1,$2,$3,$4" class="tooltip-word">`, version))
	} else if strings.Contains(content, `<ref onclick="bn(`) {
		content = bnDoubleRe.ReplaceAllString(content, fmt.Sprintf(`<ref data-word="bn,%s,$1,$2,$3,$4" class="tooltip-word">`, version))
	}

	lexData := staticdata.Get().LexicalData
	replaceLex := func(re *regexp.Regexp, s string) string {
		return re.ReplaceAllStringFunc(s, func(m string) string {
			sub := re.FindStringSubmatch(m)
			if len(sub) < 2 {
				return m
			}
			entry := sub[1]
			if vals, ok := lexData[entry]; ok && len(vals) > 0 {
				return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">%s`, entry, vals[0])
			}
			if vals, ok := lexData[entry+"a"]; ok && len(vals) > 0 {
				return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">%s`, entry, vals[0])
			}
			return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">`, entry)
		})
	}
	if strings.Contains(content, "<ref onclick='lex(") {
		content = replaceLex(lexSingleRe, content)
	} else if strings.Contains(content, `<ref onclick="lex(`) {
		content = replaceLex(lexDoubleRe, content)
	}

	if strings.Contains(content, "</heb>") {
		content = "<div style='display: inline-block; direction: rtl;'>" + content + "</div>"
	}
	return content
}

// ApplyVerseHighlightsHTML wraps highlighted verses in chapter HTML with theme-appropriate inline styles.
func ApplyVerseHighlightsHTML(content string, b, c int, highlights map[string]string, darkMode bool, palette map[string][2]string) string {
	if len(highlights) == 0 || content == "" {
		return content
	}
	prefix := fmt.Sprintf("%d.%d.", b, c)
	themeIdx := 0
	if darkMode {
		themeIdx = 1
	}
	for k, color := range highlights {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		styles, ok := palette[color]
		if !ok {
			continue
		}
		vNum := strings.TrimPrefix(k, prefix)
		re := regexp.MustCompile(fmt.Sprintf(`(?s)(<vid id="v%d\.%d\.%s"[^>]*>.*?</vid>(?:(?!</?vid\b|</?(?:br|div|p|h[1-6]|table|tr)\b).)*)`, b, c, regexp.QuoteMeta(vNum)))
		loc := re.FindStringIndex(content)
		if loc != nil {
			matched := content[loc[0]:loc[1]]
			wrapped := fmt.Sprintf(`<span style="%s border-radius: 4px; padding: 1px 3px;">%s</span>`, styles[themeIdx], matched)
			content = content[:loc[0]] + wrapped + content[loc[1]:]
		}
	}
	return content
}

func StripHTML(s string) string {
	return strings.TrimSpace(stripTagsRe.ReplaceAllString(s, ""))
}

func HTMLToPlainText(s string) string {
	if s == "" {
		return ""
	}
	plain := brSpaceRe.ReplaceAllString(s, "\n")
	plain = blockCloseRe.ReplaceAllString(plain, "\n")
	plain = stripTagsRe.ReplaceAllString(plain, " ")
	plain = html.UnescapeString(plain)
	plain = multiSpaceRe.ReplaceAllString(plain, " ")
	plain = multiNewlineRe.ReplaceAllString(plain, "\n\n")
	lines := strings.Split(plain, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
