package publish

import (
	"context"
	"maps"
	"mime"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"feishu-nextjs-blog/internal/docx"
)

type asset struct {
	Pathname    string `json:"pathname"`
	URL         string `json:"url"`
	ContentType string `json:"contentType,omitempty"`
	UpdatedAt   string `json:"updatedAt"`
}

var unsafeFile = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
var extensions = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif", "image/svg+xml": ".svg",
	"application/pdf": ".pdf", "text/plain": ".txt", "application/json": ".json",
}

func (p *publication) resolve(ctx context.Context, file docx.Asset, directory string) (asset, bool, error) {
	if existing, ok := p.assets[file.Token]; ok {
		exists, err := p.storage.AssetExists(ctx, existing.Pathname)
		if err != nil || exists {
			return existing, true, err
		}
	}
	data, media, disposition, err := p.client.Download(ctx, file.Token, file.Type)
	if err != nil {
		return asset{}, false, err
	}
	_, params, _ := mime.ParseMediaType(disposition)
	name := file.Token + extensions[media]
	if params["filename"] != "" {
		name = file.Token + "-" + params["filename"]
	}
	pathname := directory + "/" + strings.Trim(unsafeFile.ReplaceAllString(name, "-"), "-")
	url, err := p.storage.PutAsset(ctx, pathname, media, data)
	if err != nil {
		return asset{}, false, err
	}
	return asset{Pathname: pathname, URL: url, ContentType: media, UpdatedAt: time.Now().UTC().Format(dateFormat)}, false, nil
}

func (p *publication) media(ctx context.Context, files map[string]docx.Asset, cover string) (map[string]string, []string, error) {
	unique := map[string]docx.Asset{}
	for _, file := range files {
		unique[file.Token] = file
	}
	_, sharedCover := unique[cover]
	if cover != "" && !sharedCover {
		unique[cover] = docx.Asset{Token: cover, Type: "image"}
	}
	tokens := slices.Sorted(maps.Keys(unique))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	resolved := make([]asset, len(tokens))
	reused := make([]bool, len(tokens))
	for i, token := range tokens {
		group.Go(func() error {
			file := unique[token]
			directory := file.Type
			if token == cover && !sharedCover {
				directory = "cover"
			}
			var err error
			resolved[i], reused[i], err = p.resolve(ctx, file, directory)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, nil, err
	}
	urls := map[string]string{}
	for i, token := range tokens {
		if reused[i] {
			p.reusedAssets++
		} else {
			p.downloaded++
		}
		p.assets[token] = resolved[i]
		if token != cover || sharedCover {
			urls[token] = resolved[i].URL
		}
	}
	if tokens == nil {
		tokens = []string{}
	}
	return urls, tokens, nil
}

func (p *publication) prune(ctx context.Context, documents map[string]documentState) (int, int) {
	active := map[string]bool{}
	for _, d := range documents {
		for _, t := range d.AssetTokens {
			active[t] = true
		}
	}
	paths := map[string]bool{}
	for token := range active {
		paths[p.assets[token].Pathname] = true
	}
	var deleted, failed int
	for token, a := range p.assets {
		if active[token] {
			continue
		}
		if !paths[a.Pathname] {
			if err := p.storage.Remove(ctx, "assets/"+a.Pathname); err != nil {
				failed++
				continue
			}
			deleted++
		}
		delete(p.assets, token)
	}
	return deleted, failed
}
