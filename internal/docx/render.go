package docx

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"
)

type Asset struct {
	Token string `json:"token"`
	Type  string `json:"type"`
}

type Result struct {
	Markdown   string           `json:"markdown"`
	FileTokens map[string]Asset `json:"fileTokens"`
	Meta       map[string]any   `json:"meta"`
}

type renderer struct {
	blocks map[string]block
	names  map[string]string
	order  map[string]int
	result Result
	err    error
	visits int
}

func Render(documentID string, blocks []map[string]any, userName func(string) (string, error)) (Result, error) {
	r := renderer{
		blocks: make(map[string]block, len(blocks)), names: map[string]string{}, order: map[string]int{},
		result: Result{FileTokens: map[string]Asset{}, Meta: object{}},
	}
	var ids []string
	for _, raw := range blocks {
		b, mentions, err := parseBlock(raw)
		if err != nil {
			return Result{}, err
		}
		if _, exists := r.blocks[b.id]; exists || b.id == "" {
			return Result{}, errors.New("invalid or duplicate Feishu block ID")
		}
		r.blocks[b.id] = b
		for _, id := range mentions {
			if _, seen := r.names[id]; !seen {
				ids = append(ids, id)
				r.names[id] = ""
			}
		}
	}
	if r.blocks[documentID].kind != page {
		return Result{}, errors.New("missing Feishu document root")
	}
	for _, parent := range r.blocks {
		n := 0
		for _, id := range parent.children {
			child, ok := r.blocks[id]
			if !ok {
				return Result{}, errors.New("missing Feishu child block")
			}
			if child.kind == ordered && child.parent == parent.id {
				n++
				r.order[id] = n
			} else {
				n = 0
			}
		}
	}
	if userName != nil {
		for _, id := range ids {
			name, err := userName(id)
			if err != nil {
				break
			}
			r.names[id] = name
		}
	}
	r.result.Markdown = r.render(documentID, 0, block{})
	if r.err != nil {
		return Result{}, r.err
	}
	return r.result, nil
}

func (r *renderer) pageMeta(id string) bool {
	for range len(r.blocks) {
		b := r.blocks[id]
		if b.kind == code {
			part := obj(b.raw["code"])
			if integer(obj(part["style"])["language"]) != 67 {
				return false
			}
			content := strings.TrimSpace(r.text(part, page))
			if content == "" {
				return false
			}
			var meta object
			if yaml.Unmarshal([]byte(content), &meta) == nil && meta != nil {
				if date, ok := meta["date"].(time.Time); ok {
					meta["date"] = date.UTC().Format("2006-01-02T15:04:05.000Z")
				}
				r.result.Meta = meta
			}
			return true
		}
		if len(b.children) == 0 {
			return false
		}
		id = b.children[0]
	}
	r.err = errors.New("cycle in Feishu page metadata")
	return false
}

func (r *renderer) page(b block) string {
	var out strings.Builder
	out.WriteString("# " + r.text(obj(b.raw["page"]), page) + "\n")
	for i, id := range b.children {
		if i == 0 && r.pageMeta(id) {
			continue
		}
		var next block
		if i+1 < len(b.children) {
			next = r.blocks[b.children[i+1]]
		}
		if part := r.render(id, 0, next); part != "" {
			out.WriteString(part)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func (r *renderer) children(b block, level int, join string) string {
	var out strings.Builder
	for i, id := range b.children {
		if i > 0 {
			out.WriteString(join)
		}
		if b.kind == quoteContainer {
			out.WriteString("> ")
		}
		out.WriteString(r.render(id, level, block{}))
	}
	return out.String()
}

func (r *renderer) list(b block, indent int, next block) string {
	label, field := "- ", "bullet"
	if b.kind == ordered {
		label, field = strconv.Itoa(max(r.order[b.id], 1))+". ", "ordered"
	}
	value := r.text(obj(b.raw[field]), b.kind)
	if next.kind == b.kind && next.parent == b.parent && len(b.children) == 0 {
		value = strings.TrimSuffix(value, "\n")
	}
	return label + value + r.children(b, indent+1, "")
}

var searchable = regexp.MustCompile(`<code (class="language-[^"]+" data-feishu-code-background=)`)

func (r *renderer) render(id string, indent int, next block) string {
	if r.err != nil {
		return ""
	}
	b, ok := r.blocks[id]
	if !ok {
		return ""
	}
	// A document is a tree. Reject cyclic or repeated expansion before publishing.
	r.visits++
	if r.visits > len(r.blocks) {
		r.err = errors.New("invalid Feishu block tree")
		return ""
	}
	pad := strings.Repeat("    ", indent)
	var value string
	switch b.kind {
	case page:
		value = r.page(b)
	case text:
		value = r.text(obj(b.raw["text"]), text) + r.children(b, indent, "")
	case 3, 4, 5, 6, 7, 8, 9, 10, 11:
		n := b.kind - 2
		value = strings.Repeat("#", n) + " " + strings.TrimLeftFunc(r.text(obj(b.raw["heading"+strconv.Itoa(n)]), b.kind), unicode.IsSpace)
	case bullet, ordered:
		value = r.list(b, indent, next)
	case code:
		value = r.code(obj(b.raw["code"]))
	case quote:
		value = "> " + r.text(obj(b.raw["quote"]), quote)
	case todo:
		part := obj(b.raw["todo"])
		marker := " "
		if obj(part["style"])["done"] == true {
			marker = "x"
		}
		value = "- [" + marker + "] " + r.text(part, todo)
	case divider:
		value = "---\n"
	case file, image, board:
		value = r.asset(b)
	case cell, view, quoteContainer, synced:
		value = r.children(b, 0, "")
	case iframe:
		if src := str(obj(obj(b.raw["iframe"])["component"])["url"]); src != "" {
			value = `<iframe src="` + attribute.Replace(r.decode(src)) + "\"/>\n"
		}
	case table, grid, callout:
		switch b.kind {
		case table:
			value = r.table(obj(b.raw["table"]))
		case grid:
			value = r.grid(b)
		case callout:
			value = r.callout(b)
		}
		if strings.HasPrefix(strings.TrimSpace(value), "<") {
			value = searchable.ReplaceAllString(value, `<code data-feishu-code-searchable="true" $1`)
			if indent > 0 {
				value = indented(value, pad)
			}
		}
	}
	return pad + value
}

func indented(s, pad string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if i > 0 && line != "" {
			lines[i] = pad + line
		}
	}
	return strings.Join(lines, "\n")
}

var attribute = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "\n", "&#xA;", "\r", "&#xD;", "\t", "&#x9;")

func (r *renderer) asset(b block) string {
	kind := "image"
	if b.kind == board {
		kind = "board"
	} else if b.kind == file {
		kind = "file"
	}
	data := obj(b.raw[kind])
	token := str(data["token"])
	if token == "" {
		r.err = errors.New("missing Feishu asset token")
		return ""
	}
	r.result.FileTokens[token] = Asset{Token: token, Type: kind}
	if b.kind == file {
		return "[" + str(data["name"]) + "](" + token + ")\n"
	}
	tag := `<img src="` + attribute.Replace(token) + `"`
	for _, k := range []string{"width", "height"} {
		if n := integer(data[k]); n > 0 {
			tag += fmt.Sprintf(` src-%s="%d"`, k, n)
		}
	}
	switch integer(data["align"]) {
	case 2:
		tag += ` align="center"`
	case 3:
		tag += ` align="right"`
	}
	return tag + "/>\n"
}
