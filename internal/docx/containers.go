package docx

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

//go:embed emoji.txt
var emojiList string

var emojis = func() map[string]string {
	result := map[string]string{}
	for line := range strings.Lines(emojiList) {
		id, glyph, _ := strings.Cut(strings.TrimSpace(line), " ")
		result[id] = glyph
	}
	return result
}()

// Keep generated HTML through Markdown conversion. The article UI sanitizes it before rendering.
var gfm = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(html.WithUnsafe(), html.WithHardWraps(), html.WithXHTML()))

var htmlCode = regexp.MustCompile(`<code(?: [^>]*)?>[^<]*</code>`)
var quotedCode = strings.NewReplacer("'", "&#39;", `"`, "&quot;")
var links = regexp.MustCompile(`<a href="[^"]*"`)
var standaloneImage = regexp.MustCompile(`(?m)^(<img [^>]+/>)\n(<[^\n])`)

func (r *renderer) html(markdown string) string {
	var out bytes.Buffer
	if err := gfm.Convert([]byte(markdown), &out); err != nil {
		r.err = err
		return ""
	}
	// Match marked-xhtml for standalone images, hard breaks and query strings.
	result := strings.ReplaceAll(out.String(), "<br />\n", "<br/>")
	result = strings.ReplaceAll(result, "<li>\n<p>", "<li><p>")
	result = htmlCode.ReplaceAllStringFunc(result, func(code string) string {
		start := strings.IndexByte(code, '>') + 1
		return code[:start] + quotedCode.Replace(code[start:])
	})
	result = standaloneImage.ReplaceAllString(result, "$1\n\n$2")
	return links.ReplaceAllStringFunc(result, func(tag string) string { return strings.ReplaceAll(tag, "&amp;", "&") })
}

func (r *renderer) callout(b block) string {
	style := obj(b.raw["callout"])
	classes := "callout"
	for _, field := range []struct{ key, class string }{{"background_color", "bg"}, {"border_color", "border"}, {"text_color", "color"}} {
		if color := integer(style[field.key]); color != 0 {
			classes += fmt.Sprintf(" callout-%s-%d", field.class, color)
		}
	}
	out := "<div class=\"" + classes + "\">\n"
	if id := str(style["emoji_id"]); id != "" {
		out += "<div class='callout-emoji'>" + emojis[id] + "</div>\n"
	}
	return out + r.html(r.children(b, 0, "\n")) + "</div>\n"
}

func (r *renderer) grid(b block) string {
	var out strings.Builder
	n := integer(obj(b.raw["grid"])["column_size"])
	fmt.Fprintf(&out, "<div class=\"flex gap-3 columns-%d\" column-size=\"%d\">\n", n, n)
	for _, id := range b.children {
		col := r.blocks[id]
		if col.raw["grid_column"] == nil {
			r.err = errors.New("missing Feishu grid column")
			return ""
		}
		ratio := integer(obj(col.raw["grid_column"])["width_ratio"])
		fmt.Fprintf(&out, "<div class=\"w-[%d%%]\" width-ratio=\"%d\">\n", ratio, ratio)
		out.WriteString(r.html(r.children(col, 0, "\n")))
		out.WriteString("</div>\n")
	}
	out.WriteString("</div>\n")
	return out.String()
}

func (r *renderer) table(data object) string {
	props := obj(data["property"])
	n := integer(props["column_size"])
	ids, ok := stringsOf(data["cells"])
	if !ok || n <= 0 || len(ids)%n != 0 || len(ids) == 0 {
		r.err = errors.New("invalid Feishu table dimensions")
		return ""
	}
	widths := items(props["column_width"])
	spans := items(props["merge_info"])
	complex := false
	for _, width := range widths {
		if integer(width) > 100 {
			complex = true
		}
	}
	for _, value := range spans {
		span := obj(value)
		if integer(span["row_span"]) > 1 || integer(span["col_span"]) > 1 {
			complex = true
		}
	}
	cells := make([]string, len(ids))
	for i, id := range ids {
		content := r.render(id, 0, block{})
		if complex {
			cells[i] = strings.TrimSpace(r.html(content))
		} else {
			cells[i] = strings.ReplaceAll(strings.TrimSuffix(content, "\n"), "\n", "<br/>")
		}
	}
	if complex {
		return htmlTable(cells, n, props, widths, spans)
	}
	var out strings.Builder
	out.WriteByte('|')
	for i := range n {
		label := "   "
		if props["header_row"] == true && cells[i] != "" {
			label = cells[i]
		}
		out.WriteString(label + "|")
	}
	out.WriteString("\n|" + strings.Repeat("---|", n) + "\n")
	if props["header_row"] == true {
		cells = cells[n:]
	}
	for len(cells) > 0 {
		out.WriteString("|" + strings.Join(cells[:n], "|") + "|\n")
		cells = cells[n:]
	}
	return out.String()
}

func htmlTable(cells []string, n int, props object, widths, spans []any) string {
	var out strings.Builder
	out.WriteString("<table")
	for _, field := range []string{"header_column", "header_row"} {
		if props[field] == true {
			fmt.Fprintf(&out, ` %s="1"`, field)
		}
	}
	out.WriteString(">\n<colgroup>\n")
	for i := range n {
		out.WriteString("<col")
		if i < len(widths) && integer(widths[i]) > 0 {
			fmt.Fprintf(&out, ` width="%d"`, integer(widths[i]))
		}
		out.WriteString("/>\n")
	}
	out.WriteString("</colgroup>\n")
	skip := make([]bool, len(cells))
	for i, value := range cells {
		header := props["header_row"] == true && i < n
		if i == 0 {
			if header {
				out.WriteString("<thead>\n")
			} else {
				out.WriteString("<tbody>\n")
			}
		}
		if i%n == 0 {
			out.WriteString("<tr>")
		}
		if !skip[i] {
			tag := "td"
			if header {
				tag = "th"
			}
			out.WriteString("<" + tag)
			if i < len(spans) {
				span := obj(spans[i])
				rows, cols := integer(span["row_span"]), integer(span["col_span"])
				if rows > 1 {
					fmt.Fprintf(&out, ` rowspan="%d"`, rows)
					for j := 1; j < rows && i+j*n < len(skip); j++ {
						skip[i+j*n] = true
					}
				}
				if cols > 1 {
					fmt.Fprintf(&out, ` colspan="%d"`, cols)
					for j := 1; j < cols && i+j < len(skip); j++ {
						skip[i+j] = true
					}
				}
			}
			out.WriteString(">" + value + "</" + tag + ">")
		}
		if (i+1)%n == 0 {
			out.WriteString("</tr>\n")
			if header {
				out.WriteString("</thead>\n<tbody>\n")
			}
		}
	}
	out.WriteString("</tbody>\n</table>\n")
	return out.String()
}
