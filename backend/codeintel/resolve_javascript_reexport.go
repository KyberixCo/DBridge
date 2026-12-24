package codeintel

import (
	"context"
	"strings"
)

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
	var stars map[string]string
	var multiStars map[string][]string
	var mixedStars map[string]jsMixedStar
	var catalogs map[string]map[string]bool
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ref.Kind == jsDirectExportCatalogKind {
			if catalogs == nil {
				catalogs = make(map[string]map[string]bool)
			}
			catalogs[ref.Path] = ref.jsStarReserved.names
			continue
		}
		if ref.Kind != jsReexportKind {
			continue
		}
		if ref.key.domain == jsStarExportBinding {
			if ref.jsStarReserved != nil {
				if mixedStars == nil {
					mixedStars = make(map[string]jsMixedStar)
				}
				mixedStars[ref.Path] = jsMixedStar{origin: ref.key.scope, reserved: ref.jsStarReserved.names}
			} else {
				if stars == nil {
					stars = make(map[string]string)
				}
				if first, ok := stars[ref.Path]; ok {
					if multiStars == nil {
						multiStars = make(map[string][]string)
					}
					multiStars[ref.Path] = []string{first, ref.key.scope}
					delete(stars, ref.Path)
				} else if group, ok := multiStars[ref.Path]; ok {
					multiStars[ref.Path] = append(group, ref.key.scope)
				} else {
					stars[ref.Path] = ref.key.scope
				}
			}
			continue
		}
		key := ref.jsReexportKey()
		if ref.key.domain == jsNamespaceExport {
			if i.jsNamespaceOrigins == nil {
				i.jsNamespaceOrigins = make(map[declarationKey]string)
			}
			i.jsNamespaceOrigins[key] = ref.key.scope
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

	if err := i.collectJSStarOrigins(ctx, stars); err != nil {
		return err
	}
	if err := i.collectJSMixedStarOrigins(ctx, mixedStars); err != nil {
		return err
	}
	if err := i.collectJSMultiStarTargets(ctx, multiStars, catalogs); err != nil {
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

func (i *Index) jsNamespaceMemberOrigin(key declarationKey) declarationKey {
	// Both parts are plain identifiers; a dot separates the namespace slot
	// from the requested member without changing the outward call spelling.
	alias, member, ok := strings.Cut(key.name, ".")
	if ok {
		if origin := i.jsNamespaceOrigins[declarationKey{"js-export", key.scope, alias}]; origin != "" {
			return declarationKey{"js-export", origin, member}
		}
	}
	return declarationKey{}
}
