package codeintel

import (
	"context"
	"strings"
)

type jsNamespaceGraph struct {
	stars            jsStarGraph
	direct           map[declarationKey]string
	edges            map[declarationKey]declarationKey
	indirectCatalogs map[string]map[string]bool
}

func (g jsNamespaceGraph) next(slot declarationKey) (declarationKey, bool) {
	if from, explicit := g.edges[slot]; explicit {
		return from, true
	}
	if edge, ok := g.stars.mixed[slot.scope]; jsMayFollowStar(slot) && ok && !edge.reserved[slot.name] {
		slot.scope = edge.origin
		return slot, true
	}
	return declarationKey{}, false
}

// Resolve the namespace-valued prefixes before the callable alias pass
// consumes its edges and the star passes gather their requested names.
func (i *Index) collectJSNamespacePaths(ctx context.Context, graph jsNamespaceGraph) error {
	if len(graph.direct) == 0 {
		return ctx.Err()
	}
	i.jsNamespaceOrigins = make(map[declarationKey]string)
	remaining := maxJSMixedStarStates
	var chain []declarationKey
	lookup := func(slot declarationKey) string {
		chain = chain[:0]
		var origin string
		for slot.domain == "js-export" && ctx.Err() == nil {
			slot = i.jsNamespaceSlot(slot)
			if known, ok := i.jsNamespaceOrigins[slot]; ok {
				origin = known
				break
			}
			if len(i.jsNamespaceOrigins) >= maxJSMixedStarStates {
				break
			}
			// An empty entry is either in progress (a cycle if seen again)
			// or a namespace slot whose origin could not be proved.
			i.jsNamespaceOrigins[slot] = ""
			chain = append(chain, slot)
			if direct := graph.direct[slot]; direct != "" {
				origin = direct
				break
			}
			if next, ok := graph.next(slot); ok {
				slot = next
				continue
			}
			if group, ok := graph.stars.multi[slot.scope]; jsMayFollowStar(slot) && ok && !group.reserved[slot.name] {
				origin, _ = i.jsMultiStarOrigin(ctx, slot.scope, graph.stars, &remaining, func(module string) (string, jsStarLeaf) {
					return i.jsNamespaceMergeLeaf(ctx, module, slot.name, graph, &remaining)
				})
			}
			break
		}
		for _, visited := range chain {
			i.jsNamespaceOrigins[visited] = origin
		}
		return origin
	}
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ref.key.domain == jsNamespaceMember {
			i.jsNamespacePath(ref.key, lookup)
		}
	}
	return ctx.Err()
}

func (i *Index) jsNamespaceMergeLeaf(ctx context.Context, module, name string, graph jsNamespaceGraph, remaining *int) (string, jsStarLeaf) {
	slot := declarationKey{"js-export", module, name}
	if origin := graph.direct[slot]; origin != "" {
		return origin, jsStarClosed
	}
	if from, explicit := graph.edges[slot]; explicit {
		// An explicit alias is not an absent wildcard branch. Prove it
		// through a linear path or keep the merge unresolved.
		seen := make(map[declarationKey]bool)
		for from.domain == "js-export" && *remaining > 0 && ctx.Err() == nil {
			*remaining -= 1
			from = i.jsNamespaceSlot(from)
			if seen[from] {
				break
			}
			seen[from] = true
			if origin := graph.direct[from]; origin != "" {
				return origin, jsStarClosed
			}
			from, _ = graph.next(from)
		}
		return "", jsStarOpaque
	}
	if graph.stars.reserved(module, name) {
		return "", jsStarOpaque
	}
	names, closed := graph.stars.catalogs[module]
	if !closed {
		names, closed = graph.indirectCatalogs[module]
	}
	if closed {
		if names[name] {
			return "", jsStarOpaque
		}
		return "", jsStarClosed
	}
	return "", jsStarForward
}

func (i *Index) jsNamespaceSlot(key declarationKey) declarationKey {
	if jsMayFollowStar(key) {
		if pure := i.jsStarOrigins[key.scope]; pure != "" {
			key.scope = pure
		}
	}
	return key
}

func (i *Index) jsNamespaceMemberOrigin(key declarationKey) declarationKey {
	return i.jsNamespacePath(key, func(slot declarationKey) string {
		return i.jsNamespaceOrigins[i.jsNamespaceSlot(slot)]
	})
}

func (i *Index) jsNamespacePath(key declarationKey, lookup func(declarationKey) string) declarationKey {
	// Every intermediate member must denote a proven module namespace.
	// The finite member path bounds traversal even through mutual exports.
	for {
		slot, rest, more := strings.Cut(key.name, ".")
		if !more {
			return declarationKey{"js-export", key.scope, slot}
		}
		origin := lookup(declarationKey{"js-export", key.scope, slot})
		if origin == "" {
			return declarationKey{}
		}
		key.scope, key.name = origin, rest
	}
}
