// Package memlayers aggregates the memory layers of a context chain
// (repository, project, global) into one inherited view. A topic key defined
// in a closer layer hides the same topic key in farther layers.
package memlayers

import (
	"errors"
	"fmt"
	"strings"

	"oramcp/backend/contextchain"
	"oramcp/backend/memory"
)

// Layer is one open memory store of a chain.
type Layer struct {
	Level contextchain.Level `json:"level"`
	Name  string             `json:"name"`
	Store *memory.Store      `json:"-"`
}

// Hit is a search result annotated with the layer it came from.
type Hit struct {
	memory.SearchHit
	Level contextchain.Level `json:"layer"`
}

// Item is a listed observation annotated with its layer.
type Item struct {
	memory.Observation
	Level contextchain.Level `json:"layer"`
}

// Open opens the stores of every level present in chain, closest first.
func Open(mgr *memory.Manager, chain contextchain.Chain) ([]Layer, error) {
	if mgr == nil {
		return nil, errors.New("memory is not available")
	}
	var out []Layer
	if chain.Repo != nil {
		st, _, err := mgr.Open(chain.Repo.Root)
		if err != nil {
			return nil, err
		}
		out = append(out, Layer{Level: contextchain.LevelRepo, Name: chain.Repo.Name, Store: st})
	}
	if chain.Project != nil {
		st, err := mgr.OpenProjectLayer(chain.Project.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, Layer{Level: contextchain.LevelProject, Name: chain.Project.Name, Store: st})
	}
	st, err := mgr.OpenGlobal()
	if err != nil {
		return nil, err
	}
	return append(out, Layer{Level: contextchain.LevelGlobal, Name: "global", Store: st}), nil
}

// topics returns the topic keys of the active observations of a store.
func topics(s *memory.Store) (map[string]bool, error) {
	obs, err := s.List(memory.ListInput{Limit: 500})
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, o := range obs {
		if o.TopicKey != "" {
			out[o.TopicKey] = true
		}
	}
	return out, nil
}

func union(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}

// Search queries every layer, closest first, hides topics shadowed by closer
// layers and applies the limit after merging.
func Search(layers []Layer, in memory.SearchInput) ([]Hit, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	perLayer := in
	perLayer.Limit = 50
	out := []Hit{}
	shadow := map[string]bool{}
	for i, l := range layers {
		hits, err := l.Store.Search(perLayer)
		if err != nil {
			return nil, err
		}
		for _, h := range hits {
			if h.TopicKey != "" && shadow[h.TopicKey] {
				continue
			}
			out = append(out, Hit{SearchHit: h, Level: l.Level})
		}
		if i < len(layers)-1 {
			t, err := topics(l.Store)
			if err != nil {
				return nil, err
			}
			shadow = union(shadow, t)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// List returns the inherited view of the observations of every layer, closest
// first, hiding topics shadowed by closer layers.
func List(layers []Layer, in memory.ListInput) ([]Item, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	offset := max(in.Offset, 0)
	perLayer := in
	perLayer.Limit, perLayer.Offset = 500, 0
	out := []Item{}
	shadow := map[string]bool{}
	for i, l := range layers {
		obs, err := l.Store.List(perLayer)
		if err != nil {
			return nil, err
		}
		for _, o := range obs {
			if o.TopicKey != "" && shadow[o.TopicKey] {
				continue
			}
			out = append(out, Item{Observation: o, Level: l.Level})
		}
		if i < len(layers)-1 {
			t, err := topics(l.Store)
			if err != nil {
				return nil, err
			}
			shadow = union(shadow, t)
		}
	}
	if offset >= len(out) {
		return []Item{}, nil
	}
	out = out[offset:]
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

const (
	defaultContextBytes = 16 * 1024
	maxContextBytes     = 64 * 1024
	contextHeader       = "# Memory context"
)

func weight(l contextchain.Level) int {
	switch l {
	case contextchain.LevelRepo:
		return 50
	case contextchain.LevelProject:
		return 30
	}
	return 20
}

func sectionTitle(l Layer) string {
	switch l.Level {
	case contextchain.LevelRepo:
		return "## Repo: " + l.Name
	case contextchain.LevelProject:
		return "## Project: " + l.Name
	}
	return "## Global"
}

// Context renders one digest with a section per layer. The budget (default
// 16 KiB, max 64 KiB) is split 50/30/20 between repo, project and global
// (normalized over the layers present); budget a layer does not use passes to
// the next one. Shadowed topics are omitted from farther layers.
func Context(layers []Layer, maxBytes int, compact bool) (string, error) {
	budget := maxBytes
	if budget <= 0 {
		budget = defaultContextBytes
	}
	if budget > maxContextBytes {
		budget = maxContextBytes
	}
	var sb strings.Builder
	sb.WriteString(contextHeader + "\n")
	avail := budget - sb.Len()
	total := 0
	for _, l := range layers {
		total += weight(l.Level)
	}
	carry := 0
	shadow := map[string]bool{}
	for i, l := range layers {
		allot := avail*weight(l.Level)/total + carry
		carry = 0
		title := sectionTitle(l)
		if allot-1 < len(title)+1 {
			carry = allot
		} else {
			sec, err := l.Store.Context(memory.ContextInput{
				MaxBytes: allot - 1, Compact: compact, Title: title, ExcludeTopics: shadow,
			})
			if err != nil {
				return "", fmt.Errorf("%s: %w", title, err)
			}
			sb.WriteString("\n" + sec)
			carry = allot - 1 - len(sec)
			if carry < 0 {
				carry = 0
			}
		}
		if i < len(layers)-1 {
			t, err := topics(l.Store)
			if err != nil {
				return "", err
			}
			shadow = union(shadow, t)
		}
	}
	return sb.String(), nil
}

// Promote copies an observation one level up (repo -> project -> global) as
// active knowledge and then soft-deletes the source. It returns the copy and
// the target level. layers must contain both the source and target levels.
func Promote(layers []Layer, from contextchain.Level, id int64) (memory.Observation, contextchain.Level, error) {
	var to contextchain.Level
	switch from {
	case contextchain.LevelRepo:
		to = contextchain.LevelProject
	case contextchain.LevelProject:
		to = contextchain.LevelGlobal
	default:
		return memory.Observation{}, "", errors.New("global memory cannot be promoted further")
	}
	var src, dst *memory.Store
	for _, l := range layers {
		switch l.Level {
		case from:
			src = l.Store
		case to:
			dst = l.Store
		}
	}
	if src == nil {
		return memory.Observation{}, "", fmt.Errorf("no %s layer available", from)
	}
	if dst == nil {
		return memory.Observation{}, "", fmt.Errorf("cannot promote to %s: the repository is not part of any project; add it to a project first", to)
	}
	d, err := src.Get(id)
	if err != nil {
		return memory.Observation{}, "", err
	}
	o := d.Observation
	res, err := dst.Save(memory.SaveInput{Type: o.Type, Title: o.Title, Content: o.Content, Scope: o.Scope, TopicKey: o.TopicKey})
	if err != nil {
		return memory.Observation{}, "", err
	}
	if err := src.Delete(id, false); err != nil {
		return memory.Observation{}, "", err
	}
	return res.Observation, to, nil
}
