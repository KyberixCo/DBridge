package codeintel

import "context"

// collectJSStarOrigins collapses single-star chains once per snapshot, rather
// than walking the same chain once per named import. An empty origin records
// a cycle, so later lookups stop without a destination.
func (i *Index) collectJSStarOrigins(ctx context.Context, stars map[string]string) error {
	if len(stars) == 0 {
		return ctx.Err()
	}
	i.jsStarOrigins = make(map[string]string, len(stars))
	var chain []string
	for start := range stars {
		chain = chain[:0]
		var origin string
		for module := start; ; {
			if err := ctx.Err(); err != nil {
				return err
			}
			if known, ok := i.jsStarOrigins[module]; ok {
				origin = known
				break
			}
			next, exists := stars[module]
			if !exists {
				origin = module
				break
			}
			if next == "" {
				break
			}
			stars[module] = ""
			chain = append(chain, module)
			module = next
		}
		for _, module := range chain {
			i.jsStarOrigins[module] = origin
		}
	}
	return ctx.Err()
}

func (i *Index) jsFollowStar(key declarationKey) (declarationKey, bool) {
	if key.domain == "js-export" && key.name != "default" && key.name != "*" {
		if origin := i.jsStarOrigins[key.scope]; origin != "" {
			key.scope = origin
			return key, true
		}
	}
	return key, false
}
