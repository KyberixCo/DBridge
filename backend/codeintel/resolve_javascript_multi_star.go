package codeintel

import "context"

const jsDirectExportCatalogKind = "internal-js-direct-export-catalog"

type jsStarGroup struct {
	origins  []string
	reserved map[string]bool
}

// Resolve only requested names, bounded across the snapshot. A closed
// catalog distinguishes an absent name from a present nonfunction or an
// unindexed module; only the former can be ignored during a merge.
func (i *Index) collectJSMultiStarTargets(ctx context.Context, multi map[string]jsStarGroup, mixed map[string]jsMixedStar, catalogs map[string]map[string]bool) error {
	if len(multi) == 0 {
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
		group, known := multi[key.scope]
		if !known || group.reserved[key.name] || seen[key] {
			continue
		}
		seen[key] = true
		origin, err := i.jsMultiStarOrigin(ctx, key, multi, mixed, catalogs, &remaining)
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

func (i *Index) jsMultiStarOrigin(ctx context.Context, key declarationKey, multi map[string]jsStarGroup, mixed map[string]jsMixedStar, catalogs map[string]map[string]bool, remaining *int) (string, error) {
	queue := []string{key.scope}
	visited := map[string]bool{key.scope: true}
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
		group, multiple := multi[module]
		edge, single := mixed[module]
		names, closed := catalogs[module]
		// An explicit slot stops this branch before any wildcards, even
		// when the slot has no independently proven callable target.
		if closed || group.reserved[key.name] || edge.reserved[key.name] {
			if !closed || names[key.name] {
				if origin != "" && origin != module {
					return "", nil
				}
				origin = module
			}
			continue
		}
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
