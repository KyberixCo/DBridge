package codeintel

import "context"

const jsDirectExportCatalogKind = "internal-js-direct-export-catalog"

// Resolve only requested names, bounded across the snapshot. A closed
// catalog distinguishes an absent name from a present nonfunction or an
// unindexed module; only the former can be ignored during a merge.
func (i *Index) collectJSMultiStarTargets(ctx context.Context, multi map[string][]string, catalogs map[string]map[string]bool) error {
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
		if len(multi[key.scope]) == 0 || seen[key] {
			continue
		}
		seen[key] = true
		origin, err := i.jsMultiStarOrigin(ctx, key, multi, catalogs, &remaining)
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

func (i *Index) jsMultiStarOrigin(ctx context.Context, key declarationKey, multi map[string][]string, catalogs map[string]map[string]bool, remaining *int) (string, error) {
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
		if names, closed := catalogs[module]; closed {
			if names[key.name] {
				if origin != "" && origin != module {
					return "", nil
				}
				origin = module
			}
			continue
		}
		branches, known := multi[module]
		if !known {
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
