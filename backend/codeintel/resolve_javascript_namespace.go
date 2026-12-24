package codeintel

import (
	"context"
	"strings"
)

// Resolve the namespace-valued prefixes before the callable alias pass
// consumes its edges and the star passes gather their requested names.
func (i *Index) collectJSNamespacePaths(ctx context.Context, edges map[declarationKey]declarationKey, mixed map[string]jsMixedStar) error {
	if len(i.jsNamespaceOrigins) == 0 {
		return ctx.Err()
	}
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
			if from, explicit := edges[slot]; explicit {
				slot = from
				continue
			}
			if edge, ok := mixed[slot.scope]; jsMayFollowStar(slot) && ok && !edge.reserved[slot.name] {
				slot.scope = edge.origin
				continue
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
