package blog

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/vercel/vercel-go/blob"

	"feishu-nextjs-blog/data"
	"feishu-nextjs-blog/internal/httpx"
)

const localDir = ".cache/feishu-blog"
const assetDir = "public/local-feishu-assets"
const prefix = "feishu-blog/"

//go:embed schemas.json
var schemaData []byte
var schemas = map[string]*jsonschema.Schema{}

func init() {
	var docs map[string]any
	if err := json.Unmarshal(schemaData, &docs); err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	for file, doc := range docs {
		if err := compiler.AddResource(file, doc); err != nil {
			panic(err)
		}
		schemas[file] = compiler.MustCompile(file)
	}
}

type Store struct {
	client *blob.Client
}

func StorageName() string {
	if httpx.Env("VERCEL") != "" && httpx.Env("BLOB_READ_WRITE_TOKEN") != "" {
		return "blob"
	}
	return "local"
}

func Open() (*Store, error) {
	s := new(Store)
	if StorageName() == "blob" {
		client, err := blob.NewFromToken(httpx.Env("BLOB_READ_WRITE_TOKEN"), &blob.ClientOptions{HTTPClient: &http.Client{Timeout: 30 * time.Second}})
		if err != nil {
			return nil, err
		}
		s.client = client
	}
	return s, nil
}

func valid(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\\x00")
}

func (s *Store) read(ctx context.Context, name string) ([]byte, error) {
	if !valid(name) {
		return nil, fs.ErrInvalid
	}
	if s.client != nil {
		// Public Blob stores reject the cache=0 query added by SkipCache.
		result, err := s.client.Get(ctx, prefix+name, nil)
		var missing *blob.NotFoundError
		if errors.As(err, &missing) {
			return nil, nil
		}
		return result.Data, err
	}
	raw, err := os.ReadFile(filepath.Join(localDir, name))
	if errors.Is(err, fs.ErrNotExist) {
		raw, err = data.Seed.ReadFile(prefix + name)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return raw, err
}

func validate(name string, raw []byte) error {
	schema := schemas[name]
	if strings.HasPrefix(name, "articles/") {
		schema = schemas["article.json"]
	}
	if schema == nil {
		return fs.ErrInvalid
	}
	var record any
	if err := json.Unmarshal(raw, &record); err != nil {
		return err
	}
	if err := schema.Validate(record); err != nil {
		return fmt.Errorf("invalid blog artifact %s: %w", name, err)
	}
	return nil
}

// A missing artifact and a corrupt artifact must never trigger the same cleanup.
func (s *Store) Read(ctx context.Context, name string, dst any) ([]byte, error) {
	raw, err := s.read(ctx, name)
	if err != nil || raw == nil {
		return nil, err
	}
	if err := validate(name, raw); err != nil {
		return nil, err
	}
	return raw, json.Unmarshal(raw, dst)
}
func (s *Store) ReadArticle(ctx context.Context, slug, token string) (*Article, []byte, error) {
	if slug == "" || path.Base(slug) != slug || !valid(slug) {
		return nil, nil, fs.ErrInvalid
	}
	var article Article
	raw, err := s.Read(ctx, "articles/"+slug+".json", &article)
	if err != nil || raw == nil || article.Slug != slug || article.SourceNodeToken != token {
		return nil, nil, err
	}
	return &article, raw, nil
}

func (s *Store) Write(ctx context.Context, name string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err = validate(name, raw); err != nil {
		return err
	}
	_, err = s.put(ctx, localDir, prefix, name, "application/json", raw)
	return err
}

func (s *Store) put(ctx context.Context, dir, base, name, media string, body []byte) (string, error) {
	if !valid(name) {
		return "", fs.ErrInvalid
	}
	if s.client != nil {
		if media == "" {
			media = "application/octet-stream"
		}
		res, err := s.client.Put(ctx, base+name, body, &blob.PutOptions{ContentType: media, AllowOverwrite: blob.OverwriteAllow})
		return res.URL, err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if err = root.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return "", err
	}
	tmp := filepath.Join(filepath.Dir(name), ".sync-"+rand.Text())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return "", err
	}
	defer root.Remove(tmp)
	_, err = f.Write(body)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = root.Rename(tmp, name)
	}
	return "/local-feishu-assets/" + name, err
}

func (s *Store) AssetExists(ctx context.Context, name string) (bool, error) {
	if !valid(name) {
		return false, fs.ErrInvalid
	}
	if s.client != nil {
		_, err := s.client.Head(ctx, prefix+"assets/"+name, nil)
		var missing *blob.NotFoundError
		if errors.As(err, &missing) {
			return false, nil
		}
		return err == nil, err
	}
	_, err := os.Stat(filepath.Join(assetDir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) PutAsset(ctx context.Context, name, media string, body []byte) (string, error) {
	return s.put(ctx, assetDir, prefix+"assets/", name, media, body)
}
func (s *Store) Remove(ctx context.Context, name string) error {
	dir, local := localDir, name
	if after, ok := strings.CutPrefix(name, "assets/"); ok {
		dir, local = assetDir, after
	} else if !strings.HasPrefix(name, "articles/") {
		return fs.ErrInvalid
	}
	if !valid(local) {
		return fs.ErrInvalid
	}
	if s.client != nil {
		return s.client.Delete(ctx, prefix+name, nil)
	}
	root, err := os.OpenRoot(dir)
	if err == nil {
		defer root.Close()
		err = root.Remove(local)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
