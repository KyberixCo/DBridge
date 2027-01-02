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
	proof := i.newJSMergeProof(graph)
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
				origin = proof.namespace(ctx, slot.scope, slot.name)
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
		for _, key := range ref.jsKeys() {
			if key.domain == jsNamespaceMember {
				i.jsNamespacePath(key, lookup)
			}
		}
	}
	return ctx.Err()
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
