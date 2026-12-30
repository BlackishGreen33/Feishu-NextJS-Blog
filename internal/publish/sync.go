package publish

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"feishu-nextjs-blog/internal/blog"
	"feishu-nextjs-blog/internal/feishu"
)

type documentState struct {
	Slug        string   `json:"slug"`
	DocumentID  string   `json:"sourceDocumentId"`
	Version     int      `json:"contentVersion,omitempty"`
	EditTime    string   `json:"objEditTime,omitempty"`
	RevisionID  string   `json:"revisionId,omitempty"`
	CoverToken  string   `json:"coverToken,omitempty"`
	AssetTokens []string `json:"assetTokens"`
}

type syncState struct {
	GeneratedAt string                   `json:"generatedAt"`
	Source      string                   `json:"source"`
	Documents   map[string]documentState `json:"documents"`
	Assets      map[string]asset         `json:"assets"`
}

type publication struct {
	storage                  *blog.Store
	client                   *feishu.Client
	assets                   map[string]asset
	downloaded, reusedAssets int
}

type change struct {
	document feishu.Document
	prior    documentState
	original *blog.Article
	bytes    []byte
	fresh    *sourceArticle
	current  bool
}

func (st documentState) matches(d feishu.Document) bool {
	if st.DocumentID != d.DocumentID || st.Version != contentVersion || st.CoverToken != d.CoverToken {
		return false
	}
	if d.RevisionID != "" {
		return d.RevisionID == st.RevisionID
	}
	return d.UpdatedAt != "" && d.UpdatedAt == st.EditTime
}

func (p *publication) prepare(ctx context.Context, docs []feishu.Document, state syncState, index blog.Index) ([]change, error) {
	oldSlugs := map[string]string{}
	for _, a := range index.Articles {
		oldSlugs[a.SourceNodeToken] = a.Slug
	}
	changes := make([]change, len(docs))
	group, work := errgroup.WithContext(ctx)
	group.SetLimit(3)
	for i, d := range docs {
		group.Go(func() error {
			ch := &changes[i]
			ch.document = d
			ch.prior = state.Documents[d.NodeToken]
			ch.prior.Slug = cmp.Or(ch.prior.Slug, oldSlugs[d.NodeToken])
			if ch.prior.Slug != "" {
				var err error
				ch.original, ch.bytes, err = p.storage.ReadArticle(work, ch.prior.Slug, d.NodeToken)
				if err != nil {
					return err
				}
			}
			latest, err := p.client.Inspect(work, d)
			if err == nil {
				ch.document = latest
				ch.current = ch.original != nil && ch.prior.matches(latest)
				if !ch.current {
					ch.fresh, err = render(work, p.client, latest)
				}
			}
			if err != nil {
				log.Printf("Feishu document %d could not be refreshed, previous version available: %t", i, ch.original != nil)
			}
			return work.Err()
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	active := changes[:0]
	for _, ch := range changes {
		if ch.fresh != nil || ch.original != nil {
			active = append(active, ch)
		}
	}
	return active, nil
}

func assign(changes []change, aliases map[string]blog.Redirect) (map[string]string, map[string]string) {
	used := map[string]bool{}
	for slug := range aliases {
		used[slug] = true
	}
	for _, ch := range changes {
		if ch.prior.Slug != "" {
			used[ch.prior.Slug] = true
		}
	}
	slugs, rewrites := map[string]string{}, map[string]string{}
	for _, ch := range changes {
		token, prior := ch.document.NodeToken, ch.prior.Slug
		preferred := prior
		if ch.fresh != nil {
			preferred = ch.fresh.preferredSlug
		}
		if _, alias := aliases[preferred]; preferred == prior && !alias {
			delete(used, preferred)
		}
		suffix := strings.ToLower(token[max(0, len(token)-6):])
		base := cmp.Or(preferred, suffix)
		slug := base
		if used[slug] {
			slug = base + "-" + suffix
			for n := 2; used[slug]; n++ {
				slug = base + "-" + suffix + "-" + strconv.Itoa(n)
			}
		}
		used[slug] = true
		slugs[token] = slug
		if prior != "" && prior != slug {
			aliases[prior] = blog.Redirect{SourceNodeToken: token, TargetSlug: slug}
			rewrites["/blog/"+prior] = "/blog/" + slug
		}
	}
	for from, a := range aliases {
		if slug := slugs[a.SourceNodeToken]; slug != "" {
			a.TargetSlug = slug
			aliases[from] = a
		}
	}
	return slugs, rewrites
}

func (p *publication) publishArticle(ctx context.Context, ch change, slugs, rewrites map[string]string) (blog.Article, documentState, error) {
	d := ch.document
	slug := slugs[d.NodeToken]
	if ch.fresh == nil {
		a := *ch.original
		prior := ch.prior
		if prior.AssetTokens == nil {
			prior.AssetTokens = []string{}
			prior.DocumentID = d.DocumentID
		}
		if a.Slug != slug {
			return a, prior, errors.New("cannot reuse a reserved article slug")
		}
		if body := substitute(a.Content, rewrites, nil); body != a.Content {
			a.Content = body
			payload, err := a.WithContent(ch.bytes)
			if err != nil {
				return a, prior, err
			}
			return a, prior, p.storage.Write(ctx, "articles/"+slug+".json", payload)
		}
		return a, prior, nil
	}
	urls, tokens, err := p.media(ctx, ch.fresh.files, d.CoverToken)
	if err != nil {
		return blog.Article{}, documentState{}, err
	}
	article := ch.fresh.article(d, slug, p.assets[d.CoverToken].URL, slugs, urls)
	next := documentState{Slug: slug, DocumentID: d.DocumentID, Version: contentVersion, EditTime: d.UpdatedAt, RevisionID: d.RevisionID, CoverToken: d.CoverToken, AssetTokens: tokens}
	return article, next, p.storage.Write(ctx, "articles/"+slug+".json", article)
}

func Sync(ctx context.Context, optional bool) (map[string]any, error) {
	client, missing := feishu.New()
	if len(missing) > 0 {
		keys := strings.Join(missing, ", ")
		if optional {
			return map[string]any{"skipped": true, "reason": "Missing env: " + keys, "storage": blog.StorageName()}, nil
		}
		return nil, fmt.Errorf("Missing Feishu env vars: %s", keys)
	}
	storage, err := blog.Open()
	if err != nil {
		return nil, err
	}
	docs, err := client.List(ctx)
	if err != nil {
		return nil, err
	}
	var previous syncState
	var old blog.Index
	if _, err = storage.Read(ctx, "sync-state.json", &previous); err != nil {
		return nil, err
	}
	if _, err = storage.Read(ctx, "index.json", &old); err != nil {
		return nil, err
	}
	if previous.Assets == nil {
		previous.Assets = map[string]asset{}
	}
	p := publication{storage: storage, client: client, assets: previous.Assets}
	changes, err := p.prepare(ctx, docs, previous, old)
	if err != nil {
		return nil, err
	}
	aliases := map[string]blog.Redirect{}
	maps.Copy(aliases, old.Redirects)
	slugs, rewrites := assign(changes, aliases)
	documents := map[string]documentState{}
	articles := make([]blog.Article, 0, len(changes))
	var changed, reused, retained int
	for _, ch := range changes {
		a, state, err := p.publishArticle(ctx, ch, slugs, rewrites)
		if err != nil {
			return nil, err
		}
		switch {
		case ch.current:
			reused++
		case ch.fresh != nil:
			changed++
		default:
			retained++
		}
		articles = append(articles, a)
		documents[ch.document.NodeToken] = state
	}
	blog.Sort(articles)
	now := time.Now().UTC().Format(dateFormat)
	index := blog.Index{GeneratedAt: now, Source: "feishu", Articles: make([]blog.Summary, len(articles)), Redirects: aliases}
	search := blog.SearchIndex{GeneratedAt: now, Source: "feishu", Articles: make([]blog.SearchEntry, len(articles))}
	for i, a := range articles {
		index.Articles[i] = a.Summary
		search.Articles[i] = blog.Entry(a)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err = storage.Write(ctx, "index.json", index); err != nil {
		return nil, err
	}
	if err = storage.Write(ctx, "search-index.json", search); err != nil {
		return nil, err
	}
	// Keep media needed by the last published index until both new indexes exist.
	deleted, failed := p.prune(ctx, documents)
	state := syncState{GeneratedAt: now, Source: "feishu", Documents: documents, Assets: p.assets}
	if err = storage.Write(ctx, "sync-state.json", state); err != nil {
		return nil, err
	}
	group, cleanup := errgroup.WithContext(ctx)
	group.SetLimit(3)
	for slug := range aliases {
		group.Go(func() error { return storage.Remove(cleanup, "articles/"+slug+".json") })
	}
	if err = group.Wait(); err != nil {
		return nil, err
	}
	return map[string]any{
		"storage": blog.StorageName(), "totalDocuments": len(changes), "totalArticles": len(articles),
		"changedArticles": changed, "reusedArticles": reused, "fallbackArticles": retained,
		"downloadedAssets": p.downloaded, "reusedAssets": p.reusedAssets, "deletedAssets": deleted, "failedAssetDeletes": failed,
	}, nil
}
