package codeintel

import (
	"context"
	"fmt"
	"strings"
)

const (
	jsMergeNamespace = "ns:"
	jsMergeFunction  = "fn:"
)

// jsMergeProof identifies what one branch of a wildcard merge exports under a
// name. An identity is either a module namespace or a function declaration, so
// two routes to the same binding agree and anything else competes.
type jsMergeProof struct {
	index     *Index
	graph     jsNamespaceGraph
	remaining int
	visiting  map[declarationKey]bool
	// Failures are memoized too. A merge needs every branch, so a slot that
	// failed, even on a cycle, cannot succeed from another starting point.
	proven    map[declarationKey]string
	functions map[string]Symbol
}

func (i *Index) newJSMergeProof(graph jsNamespaceGraph) *jsMergeProof {
	return &jsMergeProof{
		index: i, graph: graph, remaining: maxJSMixedStarStates,
		visiting:  make(map[declarationKey]bool),
		proven:    make(map[declarationKey]string),
		functions: make(map[string]Symbol),
	}
}

// merge requires every wildcard branch below module to agree on one identity.
func (p *jsMergeProof) merge(ctx context.Context, module, name string) (string, error) {
	return p.index.jsMultiStarOrigin(ctx, module, p.graph.stars, &p.remaining, func(branch string) (string, jsStarLeaf) {
		return p.leaf(ctx, branch, name)
	})
}

func (p *jsMergeProof) leaf(ctx context.Context, module, name string) (string, jsStarLeaf) {
	slot := declarationKey{"js-export", module, name}
	if identity, declared := p.declared(slot); declared {
		if identity == "" {
			return "", jsStarOpaque
		}
		return identity, jsStarClosed
	}
	if from, explicit := p.graph.edges[slot]; explicit {
		// An explicit alias is not an absent wildcard branch.
		if identity := p.follow(ctx, from); identity != "" {
			return identity, jsStarClosed
		}
		return "", jsStarOpaque
	}
	if p.graph.stars.reserved(module, name) {
		return "", jsStarOpaque
	}
	names, closed := p.graph.stars.catalogs[module]
	if !closed {
		names, closed = p.graph.indirectCatalogs[module]
	}
	if closed {
		if names[name] {
			return "", jsStarOpaque
		}
		return "", jsStarClosed
	}
	return "", jsStarForward
}

// declared reports a slot bound in its own module. An empty identity means the
// binding exists but cannot be a destination.
func (p *jsMergeProof) declared(slot declarationKey) (string, bool) {
	if origin := p.graph.direct[slot]; origin != "" {
		return jsMergeNamespace + origin, true
	}
	hit, ok := p.index.targets[slot]
	if !ok {
		return "", false
	}
	if hit.duplicate || !hit.symbol.eligible || !hit.symbol.jsReexportable {
		return "", true
	}
	identity := fmt.Sprintf("%s%s:%d:%d", jsMergeFunction, hit.symbol.Path, hit.symbol.Line, hit.symbol.Column)
	p.functions[identity] = hit.symbol
	return identity, true
}

// follow proves the slot an explicit alias points at, including through further
// wildcard merges. Revisiting a slot is a cycle and proves nothing.
func (p *jsMergeProof) follow(ctx context.Context, slot declarationKey) string {
	slot = p.index.jsNamespaceSlot(slot)
	if identity, ok := p.proven[slot]; ok {
		return identity
	}
	if p.visiting[slot] || p.remaining <= 0 || ctx.Err() != nil {
		return ""
	}
	p.remaining--
	p.visiting[slot] = true
	defer delete(p.visiting, slot)

	identity, declared := p.declared(slot)
	if !declared {
		if next, ok := p.graph.next(slot); ok {
			identity = p.follow(ctx, next)
		} else if group, ok := p.graph.stars.multi[slot.scope]; ok && jsMayFollowStar(slot) && !group.reserved[slot.name] {
			// Cancellation is reported by the caller's next context check.
			identity, _ = p.merge(ctx, slot.scope, slot.name)
		}
	}
	p.proven[slot] = identity
	return identity
}

// namespace returns the module behind a merged slot, if it is a namespace.
func (p *jsMergeProof) namespace(ctx context.Context, module, name string) string {
	identity, _ := p.merge(ctx, module, name)
	origin, ok := strings.CutPrefix(identity, jsMergeNamespace)
	if !ok {
		return ""
	}
	return origin
}
