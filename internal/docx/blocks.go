package docx

import (
	"fmt"
	"math"
)

type object = map[string]any

type block struct {
	id, parent string
	kind       int
	children   []string
	raw        object
}

const (
	page           = 1
	text           = 2
	bullet         = 12
	ordered        = 13
	code           = 14
	quote          = 15
	todo           = 17
	callout        = 19
	divider        = 22
	file           = 23
	grid           = 24
	iframe         = 26
	image          = 27
	table          = 31
	cell           = 32
	view           = 33
	quoteContainer = 34
	board          = 43
	sourceSynced   = 49
	synced         = 999
)

var textFields = []string{"text", "heading1", "heading2", "heading3", "heading4", "heading5", "heading6", "heading7", "heading8", "heading9", "quote", "ordered", "bullet", "todo", "code"}

func obj(value any) object { o, _ := value.(object); return o }
func str(value any) string { s, _ := value.(string); return s }
func items(value any) []any {
	switch a := value.(type) {
	case []any:
		return a
	case []object:
		out := make([]any, len(a))
		for i, el := range a {
			out[i] = el
		}
		return out
	}
	return nil
}

func number(value any) bool {
	switch value.(type) {
	case int, float64:
		return true
	}
	return false
}

func integer(value any) int {
	switch n := value.(type) {
	case int:
		return n
	case float64:
		if n == math.Trunc(n) {
			return int(n)
		}
	}
	return 0
}

func stringsOf(value any) ([]string, bool) {
	if v, ok := value.([]string); ok {
		return v, true
	}
	a, ok := value.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, len(a))
	for i, item := range a {
		if out[i], ok = item.(string); !ok {
			return nil, false
		}
	}
	return out, true
}

func optionalStrings(o object, keys ...string) bool {
	for _, key := range keys {
		if value, exists := o[key]; exists {
			if _, ok := value.(string); !ok {
				return false
			}
		}
	}
	return true
}

func validStyle(style object) bool {
	if style == nil {
		return false
	}
	for _, key := range []string{"bold", "italic", "strikethrough", "underline", "inline_code"} {
		if value, exists := style[key]; exists {
			if _, ok := value.(bool); !ok {
				return false
			}
		}
	}
	for _, key := range []string{"text_color", "background_color"} {
		if v, ok := style[key]; ok && !number(v) {
			return false
		}
	}
	if v, ok := style["link"]; ok {
		_, valid := obj(v)["url"].(string)
		return valid
	}
	return true
}

func validElement(el object) bool {
	if el == nil {
		return false
	}
	for _, k := range []string{"text_run", "mention_user", "reminder", "mention_doc"} {
		v, ok := el[k]
		if !ok {
			continue
		}
		part := obj(v)
		if part == nil {
			return false
		}
		if style, ok := part["text_element_style"]; k != "mention_doc" && ok && !validStyle(obj(style)) {
			return false
		}
		switch k {
		case "text_run":
			if !optionalStrings(part, "content") {
				return false
			}
		case "mention_user":
			if _, ok := part["user_id"].(string); !ok {
				return false
			}
		case "reminder":
			if !optionalStrings(part, "expire_time", "notify_time") {
				return false
			}
		case "mention_doc":
			_, hasTitle := part["title"].(string)
			_, hasToken := part["token"].(string)
			if !hasTitle || !hasToken || !optionalStrings(part, "url") {
				return false
			}
		}
	}
	return true
}

func parseBlock(raw object) (block, []string, error) {
	b := block{id: str(raw["block_id"]), parent: str(raw["parent_id"]), kind: integer(raw["block_type"]), raw: raw}
	invalid := fmt.Errorf("invalid Feishu block %q", b.id)
	if _, ok := raw["block_id"].(string); !ok || !number(raw["block_type"]) || !optionalStrings(raw, "parent_id") {
		return b, nil, invalid
	}
	if children, ok := raw["children"]; ok {
		if b.children, ok = stringsOf(children); !ok {
			return b, nil, invalid
		}
	}
	if source, ok := raw["source_synced"]; ok {
		if obj(source) == nil {
			return b, nil, invalid
		}
		if b.kind == sourceSynced {
			b.kind = synced
		}
	}
	var mentions []string
	for _, key := range textFields {
		value, ok := raw[key]
		if !ok {
			continue
		}
		part := obj(value)
		if part == nil || (key == "code" && !number(obj(part["style"])["language"])) {
			return b, nil, invalid
		}
		elements, ok := part["elements"]
		if !ok {
			continue
		}
		list := items(elements)
		if list == nil {
			return b, nil, invalid
		}
		for i, item := range list {
			el := obj(item)
			if !validElement(el) {
				return b, nil, fmt.Errorf("%w: %s element %d", invalid, key, i)
			}
			if id := str(obj(el["mention_user"])["user_id"]); key != "code" && id != "" {
				mentions = append(mentions, id)
			}
		}
	}
	return b, mentions, nil
}
