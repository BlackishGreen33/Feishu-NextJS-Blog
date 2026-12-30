package feishu

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type Document struct {
	Title, NodeToken, DocumentID, SpaceID string
	CreatedAt, UpdatedAt                  string
	DocumentTitle, RevisionID, CoverToken string
}

func optional[T any](obj object, names ...string) bool {
	for _, name := range names {
		if value, exists := obj[name]; exists {
			if _, ok := value.(T); !ok {
				return false
			}
		}
	}
	return true
}

func optionalID(obj object, name string) (string, error) {
	v, exists := obj[name]
	if !exists {
		return "", nil
	}
	switch id := v.(type) {
	case string:
		return id, nil
	case float64:
		return strconv.FormatFloat(id, 'f', -1, 64), nil
	default:
		return "", fmt.Errorf("Invalid Feishu %s", name)
	}
}

func readNode(item object) (Document, error) {
	var d Document
	var titleOK, tokenOK bool
	d.Title, titleOK = item["title"].(string)
	d.NodeToken, _ = item["node_token"].(string)
	d.DocumentID, tokenOK = item["obj_token"].(string)
	d.SpaceID, _ = item["space_id"].(string)
	typ, _ := item["obj_type"].(string)
	if !titleOK || !tokenOK || d.NodeToken == "" || d.SpaceID == "" || typ == "" ||
		(typ == "docx" && d.DocumentID == "") || !optional[string](item, "parent_node_token") || !optional[bool](item, "has_child") {
		return Document{}, errors.New("Invalid Feishu wiki node")
	}
	var err error
	d.CreatedAt, err = optionalID(item, "obj_create_time")
	if err != nil {
		return Document{}, err
	}
	d.UpdatedAt, err = optionalID(item, "obj_edit_time")
	return d, err
}

func (c *Client) pages(ctx context.Context, path string, query url.Values) ([]object, error) {
	items := []object{}
	seen := map[string]bool{}
	for {
		data, err := c.get(ctx, path, query)
		if err != nil {
			return nil, err
		}
		page, ok := data["items"].([]any)
		if !ok || !optional[bool](data, "has_more") || !optional[string](data, "page_token") {
			return nil, errors.New("Invalid Feishu list response")
		}
		for _, row := range page {
			item, ok := row.(object)
			if !ok {
				return nil, errors.New("Invalid Feishu list item")
			}
			items = append(items, item)
		}
		if data["has_more"] != true {
			return items, nil
		}
		token, _ := data["page_token"].(string)
		if token == "" || seen[token] {
			return nil, errors.New("Incomplete Feishu pagination")
		}
		seen[token] = true
		query.Set("page_token", token)
	}
}

func (c *Client) List(ctx context.Context) ([]Document, error) {
	docs := []Document{}
	visited := map[string]bool{}
	var walk func(string) error
	walk = func(parent string) error {
		query := url.Values{"page_size": {"50"}}
		if parent != "" {
			query.Set("parent_node_token", parent)
		}
		items, err := c.pages(ctx, "/wiki/v2/spaces/"+url.PathEscape(c.spaceID)+"/nodes", query)
		if err != nil {
			return err
		}
		for _, item := range items {
			d, err := readNode(item)
			if err != nil {
				return err
			}
			if d.SpaceID != c.spaceID {
				return errors.New("Unexpected Feishu wiki space")
			}
			if visited[d.NodeToken] {
				return errors.New("Repeated Feishu wiki node")
			}
			visited[d.NodeToken] = true
			if item["obj_type"] == "docx" {
				docs = append(docs, d)
			}
			if item["has_child"] == true {
				if err := walk(d.NodeToken); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(""); err != nil {
		return nil, err
	}
	return docs, nil
}

func (c *Client) Inspect(ctx context.Context, d Document) (Document, error) {
	data, err := c.get(ctx, "/wiki/v2/spaces/get_node", url.Values{"token": {d.NodeToken}})
	if err != nil {
		return Document{}, err
	}
	node, _ := data["node"].(object)
	latestNode, err := readNode(node)
	if err != nil {
		return Document{}, err
	}
	if node["obj_type"] != "docx" || latestNode.SpaceID != c.spaceID || latestNode.SpaceID != d.SpaceID ||
		latestNode.NodeToken != d.NodeToken || latestNode.DocumentID != d.DocumentID {
		return Document{}, errors.New("Unexpected Feishu wiki node")
	}
	d = latestNode
	data, err = c.get(ctx, "/docx/v1/documents/"+url.PathEscape(d.DocumentID), nil)
	if err != nil {
		return Document{}, err
	}
	if _, exists := data["document"]; !exists {
		return d, nil
	}
	doc, _ := data["document"].(object)
	cover, _ := doc["cover"].(object)
	if doc["document_id"] != d.DocumentID || !optional[string](doc, "title") || !optional[object](doc, "cover") ||
		!optional[string](cover, "token") || !optional[float64](cover, "offset_ratio_x", "offset_ratio_y") {
		return Document{}, errors.New("Invalid Feishu document")
	}
	d.DocumentTitle, _ = doc["title"].(string)
	d.CoverToken, _ = cover["token"].(string)
	d.RevisionID, err = optionalID(doc, "revision_id")
	if err != nil {
		return Document{}, err
	}
	latest, err := optionalID(doc, "latest_revision_id")
	if _, ok := doc["revision_id"]; !ok {
		d.RevisionID = latest
	}
	return d, err
}

func (c *Client) Blocks(ctx context.Context, documentID string) ([]map[string]any, error) {
	return c.pages(ctx, "/docx/v1/documents/"+url.PathEscape(documentID)+"/blocks", url.Values{"document_revision_id": {"-1"}, "page_size": {"500"}})
}

func (c *Client) UserName(ctx context.Context, id string) (string, error) {
	data, err := c.get(ctx, "/contact/v3/users/"+url.PathEscape(id), url.Values{"user_id_type": {"open_id"}})
	if err != nil {
		return "", err
	}
	user, _ := data["user"].(object)
	if !optional[object](data, "user") || !optional[string](user, "name") {
		return "", errors.New("Invalid Feishu user")
	}
	name, _ := user["name"].(string)
	return name, nil
}

func ReconcileSubscriptions(ctx context.Context) (map[string]any, error) {
	c, missing := New()
	if len(missing) > 0 {
		return object{"skipped": true, "reason": "Missing Feishu configuration"}, nil
	}
	docs, err := c.List(ctx)
	if err != nil {
		return nil, err
	}
	failed := 0
	var messages []string
	for _, d := range docs {
		_, _, _, err := c.request(ctx, http.MethodPost, "/drive/v1/files/"+url.PathEscape(d.DocumentID)+"/subscribe", url.Values{"file_type": {"docx"}}, false)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			failed++
			message := strings.ReplaceAll(err.Error(), d.DocumentID, "[redacted]")
			if len(messages) < 3 && !slices.Contains(messages, message) {
				messages = append(messages, message)
			}
		}
	}
	if failed > 0 {
		log.Printf("Feishu document subscription failures (%d): %v", failed, messages)
	}
	return object{"totalDocuments": len(docs), "subscribedDocuments": len(docs) - failed, "failedDocuments": failed}, nil
}
