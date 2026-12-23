package codeintel

import "context"

const (
	jsReexportKind       = "export"
	jsLocalExportBinding = "js-local-export-binding"
	jsStarExportBinding  = "js-star-export-binding"
)

func (ref Reference) jsReexportKey() declarationKey {
	return declarationKey{"js-export", ref.Path, ref.Name}
}

func (i *Index) collectJSReexportTargets(ctx context.Context) error {
	var edges map[declarationKey]declarationKey
	var stars map[string]string
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ref.Kind != jsReexportKind {
			continue
		}
		if ref.key.domain == jsStarExportBinding {
			if stars == nil {
				stars = make(map[string]string)
			}
			stars[ref.Path] = ref.key.scope
			continue
		}
		key := ref.jsReexportKey()
		if edges == nil {
			edges = make(map[declarationKey]declarationKey)
		}
		if ref.key.domain != "js-export" && ref.key.domain != jsLocalExportBinding {
			// Block the alias and any existing direct target of the same
			// name. A direct nonfunction may have no target to invalidate.
			edges[key] = declarationKey{}
			if _, exists := i.targets[key]; exists {
				i.targets[key] = declarationTarget{duplicate: true}
			}
			continue
		}
		if _, exists := edges[key]; exists {
			edges[key] = declarationKey{}
		} else {
			edges[key] = ref.key
		}
	}

	if err := i.collectJSStarOrigins(ctx, stars); err != nil {
		return err
	}
	var chain []declarationKey
	for start := range edges {
		chain = chain[:0]
		var target declarationTarget
		for key := start; ; {
			if err := ctx.Err(); err != nil {
				return err
			}
			key, _ = i.jsFollowStar(key)
			if hit, ok := i.targets[key]; ok {
				target = hit
				break
			}
			next, exists := edges[key]
			if !exists {
				break
			}
			// Each edge is consumed only once. Revisiting a consumed edge
			// without a target means a cycle or an unresolved chain.
			delete(edges, key)
			chain = append(chain, key)
			key = next
		}
		if !target.duplicate && target.symbol.jsReexportable {
			for _, key := range chain {
				i.addTarget(key, target.symbol)
			}
		}
	}
	return ctx.Err()
}
