package codeintel

import "context"

const jsDirectExportCatalogKind = "internal-js-direct-export-catalog"

type jsStarGroup struct {
	origins  []string
	reserved map[string]bool
}

type jsStarGraph struct {
	multi    map[string]jsStarGroup
	mixed    map[string]jsMixedStar
	catalogs map[string]map[string]bool
}

type jsStarLeaf uint8

const (
	jsStarForward jsStarLeaf = iota
	jsStarClosed
	jsStarOpaque
)

// Resolve only requested names, bounded across the snapshot. A closed
// catalog distinguishes an absent name from a present nonfunction or an
// unindexed module; only the former can be ignored during a merge.
func (i *Index) collectJSMultiStarTargets(ctx context.Context, graph jsStarGraph) error {
	if len(graph.multi) == 0 {
		return ctx.Err()
	}
	remaining := maxJSMixedStarStates
	seen := make(map[declarationKey]bool)
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		if remaining == 0 {
			break
		}
		key := ref.key
		if key.domain == jsNamespaceMember {
			key = i.jsNamespaceMemberOrigin(key)
		}
		if !jsMayFollowStar(key) {
			continue
		}
		key, _ = i.jsFollowStar(key)
		group, known := graph.multi[key.scope]
		if !known || group.reserved[key.name] || seen[key] {
			continue
		}
		seen[key] = true
		origin, err := i.jsMultiStarOrigin(ctx, key.scope, graph, &remaining, func(module string) (string, jsStarLeaf) {
			if names, closed := graph.catalogs[module]; closed {
				if names[key.name] {
					return module, jsStarClosed
				}
				return "", jsStarClosed
			}
			if graph.reserved(module, key.name) {
				return module, jsStarClosed
			}
			return "", jsStarForward
		})
		if err != nil {
			return err
		}
		if origin != "" {
			hit, ok := i.targets[declarationKey{"js-export", origin, key.name}]
			if ok && !hit.duplicate && hit.symbol.eligible && hit.symbol.jsReexportable {
				i.addTarget(key, hit.symbol)
			}
		}
	}
	return ctx.Err()
}

func (g jsStarGraph) reserved(module, name string) bool {
	return g.multi[module].reserved[name] || g.mixed[module].reserved[name]
}

// Merge branch proofs only after visiting the complete reachable wildcard graph.
// A repeated origin is harmless; an opaque or competing branch is not.
func (i *Index) jsMultiStarOrigin(ctx context.Context, root string, graph jsStarGraph, remaining *int, leaf func(string) (string, jsStarLeaf)) (string, error) {
	queue := []string{root}
	visited := map[string]bool{root: true}
	var origin string
	for len(queue) != 0 {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if *remaining == 0 {
			return "", nil
		}
		*remaining -= 1
		module := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		hit, state := leaf(module)
		switch state {
		case jsStarOpaque:
			return "", nil
		case jsStarClosed:
			if hit != "" {
				if origin != "" && origin != hit {
					return "", nil
				}
				origin = hit
			}
			continue
		}
		group, multiple := graph.multi[module]
		edge, single := graph.mixed[module]
		var branches []string
		switch {
		case multiple:
			branches = group.origins
		case single:
			branches = []string{edge.origin}
		default:
			source, standalone := i.jsStarOrigins[module]
			if !standalone {
				return "", nil
			}
			if source == "" {
				continue // Standalone wildcard cycle with no exit.
			}
			branches = []string{source}
		}
		if len(branches) > *remaining {
			*remaining = 0
			return "", nil
		}
		*remaining -= len(branches)
		for _, branch := range branches {
			if !visited[branch] {
				visited[branch] = true
				queue = append(queue, branch)
			}
		}
	}
	return origin, nil
}
