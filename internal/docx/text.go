package docx

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

var shanghai, _ = time.LoadLocation("Asia/Shanghai")

func reminderText(reminder object) string {
	raw := str(reminder["expire_time"])
	if raw == "" {
		raw = str(reminder["notify_time"])
	}
	millis, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(millis) || math.Abs(millis) > 8.64e15 {
		return " 截止提醒"
	}
	return time.UnixMilli(int64(millis)).In(shanghai).Format(" 2006/01/02 15:04")
}

func (r *renderer) decode(value string) string {
	decoded, err := url.PathUnescape(value)
	if err != nil || !utf8.ValidString(decoded) {
		r.err = errors.New("invalid Feishu URL encoding")
	}
	return decoded
}

var tags = strings.NewReplacer("<", "&lt;", ">", "&gt;")

func (r *renderer) textRun(value string, style object, isCode bool) (string, bool) {
	inline := false
	before, after := "", ""
	switch {
	case style["bold"] == true:
		before, after = "<b>", "</b>"
	case style["italic"] == true:
		before, after = "<em>", "</em>"
		if strings.HasSuffix(value, ":") || strings.HasSuffix(value, "：") {
			before, after = "<i>", "</i>"
		}
	case style["strikethrough"] == true:
		before, after = "<del>", "</del>"
	case style["underline"] == true:
		before, after = "<u>", "</u>"
	case style["inline_code"] == true:
		inline = true
	case style["link"] != nil:
		before, after = "[", "]("+r.decode(str(obj(style["link"])["url"]))+")"
	}
	if !inline && !isCode {
		value = tags.Replace(value)
	}
	return before + value + after, inline
}

func (r *renderer) text(part object, kind int) string {
	elements := items(part["elements"])
	if elements == nil {
		r.err = errors.New("missing Feishu text elements")
		return ""
	}
	var out strings.Builder
	inCode := false
	for _, raw := range elements {
		el := obj(raw)
		run := obj(el["text_run"])
		value := str(run["content"])
		if kind != page && kind != code {
			if user := obj(el["mention_user"]); user != nil {
				name := r.names[str(user["user_id"])]
				if name == "" {
					name = "成员"
				}
				run, value = user, "@"+name
			} else if reminder := obj(el["reminder"]); reminder != nil {
				run, value = reminder, reminderText(reminder)
			}
		}
		inline := false
		switch {
		case run != nil:
			value, inline = r.textRun(value, obj(run["text_element_style"]), kind == code)
		case el["equation"] != nil:
			marker := "$$"
			if len(elements) > 1 {
				marker = "$"
			}
			value = marker + strings.TrimRightFunc(str(obj(el["equation"])["content"]), unicode.IsSpace) + marker
		case el["mention_doc"] != nil:
			doc := obj(el["mention_doc"])
			value = "[" + str(doc["title"]) + "](" + r.decode(str(doc["token"])) + ")"
		default:
			continue
		}
		if inline != inCode {
			out.WriteByte('`')
			inCode = inline
		}
		out.WriteString(value)
	}
	if inCode {
		out.WriteByte('`')
	}
	if out.Len() > 0 {
		out.WriteByte('\n')
	}
	return out.String()
}

var languages = strings.Fields("- text abap ada apache apex assembly bash csharp cpp c cobol css coffee d dart delphi django docker erlang fortran foxpro go groovy html htmlbars http haskell json java js julia kotlin latex lisp logo lua matlab makefile md nginx objectivec openedgeabl php perl postscript powershell prolog protobuf py r rpg rb rs sas scss sql scala scheme scratch shell swift thrift ts vbscript visualbasic xml yaml cmake diff gherkin graphql openglshadinglanguage properties solidity toml")
var codeEntities = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;", "\r", "&#13;", "\n", "&#10;", "|", "&#124;")

func (r *renderer) code(part object) string {
	lang := ""
	if n := integer(obj(part["style"])["language"]); n > 0 && n < len(languages) {
		lang = languages[n]
	}
	var content strings.Builder
	var spans [][3]int
	offset := 0
	for _, item := range items(part["elements"]) {
		run := obj(obj(item)["text_run"])
		if run == nil {
			spans = nil
			break
		}
		s := str(run["content"])
		content.WriteString(s)
		start := offset
		for _, ch := range s {
			offset += utf16.RuneLen(ch)
		}
		color := integer(obj(run["text_element_style"])["background_color"])
		if s != "" && color >= 1 && color <= 15 {
			spans = append(spans, [3]int{start, offset, color})
		}
	}
	if len(spans) == 0 {
		return "```" + lang + "\n" + strings.TrimSpace(r.text(part, code)) + "\n```\n"
	}
	if lang == "" {
		lang = "text"
	}
	ranges, _ := json.Marshal(spans)
	return `<pre><code class="language-` + lang + `" data-feishu-code-background="` + string(ranges) + `">` + codeEntities.Replace(content.String()) + "</code></pre>\n"
}
