package codeintel

import "context"

type declarationKey struct {
	domain, scope, name string
}

type declarationTarget struct {
	symbol    Symbol
	duplicate bool
}

func (i *Index) collectTargets(ctx context.Context) error {
	for _, symbol := range i.symbols {
		if err := ctx.Err(); err != nil {
			return err
		}
		if symbol.key.domain == "" {
			continue
		}
		if i.targets == nil {
			i.targets = make(map[declarationKey]declarationTarget)
		}
		if _, exists := i.targets[symbol.key]; exists {
			i.targets[symbol.key] = declarationTarget{duplicate: true}
		} else {
			i.targets[symbol.key] = declarationTarget{symbol: symbol}
		}
	}
	return ctx.Err()
}
