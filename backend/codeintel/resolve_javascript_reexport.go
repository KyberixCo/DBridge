package codeintel

import "context"

const (
	jsReexportKind       = "export"
	jsLocalExportBinding = "js-local-export-binding"
	jsStarExportBinding  = "js-star-export-binding"
	jsNamespaceExport    = "js-namespace-export"
	jsNamespaceMember    = "js-namespace-member"
	jsCommonJSExport     = "js-cjs-export"
	jsCommonJSLocal      = "js-cjs-local"
)

func (ref Reference) jsReexportKey() declarationKey {
	if ref.key.domain == jsCommonJSLocal {
		return declarationKey{jsCommonJSExport, ref.Path, ref.Name}
	}
	return declarationKey{"js-export", ref.Path, ref.Name}
}

func (i *Index) collectJSReexportTargets(ctx context.Context) error {
	var edges map[declarationKey]declarationKey
	var starGroups map[string]jsStarGroup
	var catalogs, indirectCatalogs map[string]map[string]bool
	var namespaces map[declarationKey]string
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ref.Kind == jsDirectExportCatalogKind {
			if ref.jsStarReserved.indirect {
				if indirectCatalogs == nil {
					indirectCatalogs = make(map[string]map[string]bool)
				}
				indirectCatalogs[ref.Path] = ref.jsStarReserved.names
			} else {
				if catalogs == nil {
					catalogs = make(map[string]map[string]bool)
				}
				catalogs[ref.Path] = ref.jsStarReserved.names
			}
			continue
		}
		if ref.Kind != jsReexportKind {
			continue
		}
		if ref.key.domain == jsStarExportBinding {
			if starGroups == nil {
				starGroups = make(map[string]jsStarGroup)
			}
			group := starGroups[ref.Path]
			group.origins = append(group.origins, ref.key.scope)
			if ref.jsStarReserved != nil {
				group.reserved = ref.jsStarReserved.names
			}
			starGroups[ref.Path] = group
			continue
		}
		key := ref.jsReexportKey()
		if ref.key.domain == jsNamespaceExport {
			if namespaces == nil {
				namespaces = make(map[declarationKey]string)
			}
			namespaces[key] = ref.key.scope
			continue
		}
		if edges == nil {
			edges = make(map[declarationKey]declarationKey)
		}
		if ref.key.domain != "js-export" && ref.key.domain != jsLocalExportBinding && ref.key.domain != jsCommonJSLocal {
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

	var stars map[string]string
	var mixedStars map[string]jsMixedStar
	var multiStars map[string]jsStarGroup
	for module, group := range starGroups {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch {
		case len(group.origins) > 1:
			if multiStars == nil {
				multiStars = make(map[string]jsStarGroup)
			}
			multiStars[module] = group
		case len(group.reserved) != 0:
			if mixedStars == nil {
				mixedStars = make(map[string]jsMixedStar)
			}
			mixedStars[module] = jsMixedStar{origin: group.origins[0], reserved: group.reserved}
		default:
			if stars == nil {
				stars = make(map[string]string)
			}
			stars[module] = group.origins[0]
		}
	}

	if err := i.collectJSStarOrigins(ctx, stars); err != nil {
		return err
	}
	graph := jsStarGraph{multi: multiStars, mixed: mixedStars, catalogs: catalogs}
	namespaceGraph := jsNamespaceGraph{stars: graph, direct: namespaces, edges: edges, indirectCatalogs: indirectCatalogs}
	if err := i.collectJSNamespacePaths(ctx, namespaceGraph); err != nil {
		return err
	}
	if err := i.collectJSMixedStarOrigins(ctx, mixedStars); err != nil {
		return err
	}
	if err := i.collectJSMultiStarTargets(ctx, namespaceGraph); err != nil {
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
