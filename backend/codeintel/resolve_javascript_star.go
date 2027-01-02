package codeintel

import "context"

// Bound the number of name-specific states separately from the source and file
// limits: a large fan-in can ask many names of the same mixed-star chain.
const maxJSMixedStarStates = maxIndexBytes / 256

type jsStarReservation struct {
	names    map[string]bool
	indirect bool // Closed catalog also contains explicit alias or namespace slots.
}

type jsMixedStar struct {
	origin   string
	reserved map[string]bool
}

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
	forwarded := false
	if jsMayFollowStar(key) {
		if origin := i.jsStarOrigins[key.scope]; origin != "" {
			key.scope = origin
			forwarded = true
		}
		if origin, ok := i.jsMixedStarOrigins[key]; ok {
			if origin == "" {
				return declarationKey{}, true
			}
			key.scope = origin
			forwarded = true
		}
	}
	return key, forwarded
}

func jsMayFollowStar(key declarationKey) bool {
	return key.domain == "js-export" && key.name != "default" && key.name != "*"
}

// Pure chains collapse independently of the requested name. Mixed ones can
// stop at a different explicit slot for each name, so memoize only states
// needed by the extracted occurrences and alias edges.
func (i *Index) collectJSMixedStarOrigins(ctx context.Context, mixed map[string]jsMixedStar) error {
	if len(mixed) == 0 {
		return ctx.Err()
	}
	i.jsMixedStarOrigins = make(map[declarationKey]string)
	var chain []declarationKey
	for _, ref := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, key := range ref.jsKeys() {
			if key.domain == jsNamespaceMember {
				key = i.jsNamespaceMemberOrigin(key)
			}
			if !jsMayFollowStar(key) {
				continue
			}
			chain = chain[:0]
			var terminal string
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				if pure, ok := i.jsStarOrigins[key.scope]; ok {
					if pure == "" {
						break
					}
					key.scope = pure
				}
				if known, ok := i.jsMixedStarOrigins[key]; ok {
					terminal = known
					break
				}
				edge, found := mixed[key.scope]
				if !found || edge.reserved[key.name] {
					terminal = key.scope
					break
				}
				if len(i.jsMixedStarOrigins) >= maxJSMixedStarStates {
					break
				}
				i.jsMixedStarOrigins[key] = "" // In progress, or unresolved on a cycle.
				chain = append(chain, key)
				key.scope = edge.origin
			}
			for _, key := range chain {
				i.jsMixedStarOrigins[key] = terminal
			}
		}
	}
	return ctx.Err()
}
