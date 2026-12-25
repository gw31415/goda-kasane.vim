// Package kasane is the Go side of goda-kasane.vim: the goda.vim plugin
// "kasane", which searches the lists of the editor with kasane
// (https://github.com/gw31415/kasane), a Japanese fuzzy search engine.
//
// A configuration module of the user builds the binary (see config/main.go):
//
//	func main() {
//		host.Main(kasane.Plugin(gk.Options{
//			ReadingDictionary: "/path/to/lindera-ipadic",
//		}))
//	}
//
// The options of gk.Options are in the README of kasane/go. It needs cgo.
package kasane

import (
	"context"
	"strconv"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/Shougo/goda.vim/sdk"
	gk "github.com/gw31415/kasane/go"
)

// ScriptVersion goes with s:version of autoload/goda_kasane/internal.vim:
// bump both when the requests change.
const ScriptVersion = 1

// The field of the text of an item.
const field = "text"

type plugin struct {
	opts gk.Options

	mu     sync.Mutex // guards the fields below, and is held while searching
	engine *gk.Engine
	source *gk.Source
	limit  int      // the result limit of the engine
	id     int      // the texts the editor sent last
	texts  []string // by the Key of the items
}

// Plugin returns the goda.vim plugin "kasane" searching with {opts}. The
// engine (and its dictionaries) is loaded by the first search. The number of
// results is up to each search: opts.ResultLimit is not used.
func Plugin(opts gk.Options) sdk.Plugin {
	return &plugin{opts: opts}
}

func (p *plugin) Name() string { return "kasane" }

func (p *plugin) ScriptVersion() int { return ScriptVersion }

func (p *plugin) Handlers() map[string]sdk.Handler {
	return map[string]sdk.Handler{
		"items": p.items,
		"match": p.match,
	}
}

// items(id, texts)
func (p *plugin) items(ctx context.Context, h sdk.Host, params []any) (any, error) {
	var (
		id    int
		texts []string
	)
	if err := sdk.DecodeArgs(params, &id, &texts); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return nil, err
	}
	p.id = 0
	items := make([]gk.Item, len(texts))
	for i, text := range texts {
		items[i] = gk.Item{Key: strconv.Itoa(i), Fields: []gk.Field{gk.Text(field, text)}}
	}
	if _, err := p.source.Replace(gk.ReplaceAtomic, items); err != nil {
		return nil, err
	}
	if err := p.source.SetState(gk.SourceReady, ""); err != nil {
		return nil, err
	}
	p.id, p.texts = id, texts
	return nil, nil
}

// load loads the engine, if not yet. p.mu is held.
func (p *plugin) load() error {
	if p.engine != nil {
		return nil
	}
	engine, err := gk.New(p.opts)
	if err != nil {
		return err
	}
	source, err := engine.Source("list")
	if err != nil {
		engine.Close()
		return err
	}
	p.engine, p.source = engine, source
	return nil
}

type matchOpts struct {
	Limit          int  `json:"limit"` // 0 or less: none
	MatchSeq       bool `json:"matchseq"`
	AllOccurrences bool `json:"all_occurrences"`
	Positions      bool `json:"positions"`
}

// match(id, query, opts) -> [indexes, positions, scores, composed], the best
// first; null when the texts are not those of id. The positions are indexes
// of code points; composed are the results whose text may have characters of
// several, which each editor counts in its own way.
func (p *plugin) match(ctx context.Context, h sdk.Host, params []any) (any, error) {
	var (
		id    int
		query string
		opts  matchOpts
	)
	if err := sdk.DecodeArgs(params, &id, &query, &opts); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if id != p.id {
		return nil, nil
	}
	limit := len(p.texts)
	if opts.Limit > 0 {
		limit = min(limit, opts.Limit)
	}
	if limit != p.limit {
		if err := p.engine.SetResultLimit(limit); err != nil {
			return nil, err
		}
		p.limit = limit
	}
	var flags gk.QueryFlags
	if opts.MatchSeq {
		flags |= gk.SingleTerm
	}
	if opts.AllOccurrences {
		flags |= gk.AllOccurrences
	}
	snap, err := p.engine.SearchWith(ctx, query, flags)
	if err != nil {
		return nil, err
	}

	indexes := make([]any, 0, len(snap.Results))
	positions := make([]any, 0, len(snap.Results))
	scores := make([]any, 0, len(snap.Results))
	composed := []any{}
	for _, r := range snap.Results {
		i, err := strconv.Atoi(r.Key)
		if err != nil {
			return nil, err
		}
		if opts.Positions {
			pos := runePositions(p.texts[i], r.Highlights)
			if len(pos) > 0 && mayCompose(p.texts[i]) {
				composed = append(composed, len(indexes))
			}
			positions = append(positions, pos)
		}
		indexes = append(indexes, i)
		// The rank (Tier, then Cost; lower is better) as a score.
		scores = append(scores, -(int64(r.Tier)<<32 + int64(r.Cost)))
	}
	return []any{indexes, positions, scores, composed}, nil
}

// Close unloads the engine (sdk.Closer).
func (p *plugin) Close(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.engine != nil {
		p.source.Close()
		p.engine.Close()
		p.engine, p.source, p.id = nil, nil, 0
	}
	return nil
}

// runePositions gives the sorted, distinct indexes of the runes of text that
// the highlights cover.
func runePositions(text string, highlights []gk.Highlight) []any {
	covered := make([]bool, len(text))
	for _, h := range highlights {
		for b := max(h.Start, 0); b < min(h.End, len(text)); b++ {
			covered[b] = true
		}
	}
	pos := []any{}
	for b, i := 0, 0; b < len(text); i++ {
		_, size := utf8.DecodeRuneInString(text[b:])
		for k := b; k < b+size; k++ {
			if covered[k] {
				pos = append(pos, i)
				break
			}
		}
		b += size
	}
	return pos
}

// mayCompose says whether some characters of text may be several code
// points: combining marks, and what makes a grapheme cluster otherwise
// (joiners, emoji modifiers, flags, conjoining jamo).
func mayCompose(text string) bool {
	for _, r := range text {
		if r >= 0x300 && (unicode.In(r, unicode.M, unicode.Cf) ||
			0x1100 <= r && r <= 0x11ff ||
			0x1f1e6 <= r && r <= 0x1f1ff ||
			0x1f3fb <= r && r <= 0x1f3ff) {
			return true
		}
	}
	return false
}
