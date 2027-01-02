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
		if symbol.key.domain != "" {
			i.addTarget(symbol.key, symbol)
		}
		if symbol.tsType {
			i.addTarget(declarationKey{tsTypeDomain, symbol.Path, symbol.Name}, symbol)
		}
		if symbol.jsLocalExport {
			local := symbol
			local.eligible, local.jsReexportable = true, true
			i.addTarget(declarationKey{jsLocalExportBinding, symbol.Path, symbol.Name}, local)
		}
		if symbol.jsDefaultExport {
			key := declarationKey{"js-export", symbol.Path, "default"}
			symbol.eligible = true
			symbol.jsReexportable = true
			i.addTarget(key, symbol)
		}
	}
	if err := i.collectGoAliases(ctx); err != nil {
		return err
	}
	return i.collectJSReexportTargets(ctx)
}

func (i *Index) addTarget(key declarationKey, symbol Symbol) {
	if i.targets == nil {
		i.targets = make(map[declarationKey]declarationTarget)
	}
	if _, exists := i.targets[key]; exists {
		i.targets[key] = declarationTarget{duplicate: true}
	} else {
		i.targets[key] = declarationTarget{symbol: symbol}
	}
}

const (
	javaStaticCall         = "java-static-call"
	javaConstructorCall    = "java-constructor-call"
	javaTypeReference      = "java-type-reference"
	javaExplicitMethodCall = "java-explicit-method-call"
	jsStaticMethod         = "js-static-method"
	jsInstanceMethod       = "js-method"
)

type jsUse uint8

const (
	jsCallUse jsUse = iota
	jsConstructUse
)

// jsKeys lists the module slots an occurrence may need proven.
func (ref Reference) jsKeys() [2]declarationKey {
	return [2]declarationKey{ref.key, ref.jsClass}
}

// occurrenceTarget keeps classes exclusive to `new`, and falls back to the
// static method of a class when a call names no exported function.
func (i *Index) occurrenceTarget(ref Reference, key declarationKey) (Symbol, bool) {
	if ref.pyTarget != nil {
		return *ref.pyTarget, true
	}
	if ref.psTarget != nil {
		return *ref.psTarget, true
	}
	if ref.sqlTarget != nil {
		return *ref.sqlTarget, true
	}
	if ref.plTarget != nil {
		return *ref.plTarget, true
	}
	if ref.shTarget != nil {
		return *ref.shTarget, true
	}
	if ref.goUse != nil {
		return i.goTarget(ref.goUse)
	}
	target, ok := i.referenceTarget(key)
	ok = ok && (key.domain == tsTypeDomain || (target.jsClassScope != "") == (ref.jsUse == jsConstructUse))
	if !ok && ref.jsClass.domain != "" {
		if class, found := i.referenceTarget(ref.jsClass); found && class.jsClassScope != "" {
			return i.referenceTarget(declarationKey{jsStaticMethod, class.jsClassScope, ref.jsMember})
		}
	}
	return target, ok
}

func (i *Index) referenceTarget(key declarationKey) (Symbol, bool) {
	if key.domain == tsTypeDomain {
		hit, ok := i.targets[key]
		return hit.symbol, ok && !hit.duplicate
	}
	if key.domain == javaExplicitMethodCall {
		hit, ok := i.targets[declarationKey{"java-method", key.scope, key.name}]
		return hit.symbol, ok && !hit.duplicate && (hit.symbol.eligible || hit.symbol.javaInstanceMethod)
	}
	if key.domain == javaTypeReference {
		hit, ok := i.targets[declarationKey{"java-type", key.scope, ""}]
		return hit.symbol, !i.javaStaticUncertain && !i.javaTypeUncertain && ok && !hit.duplicate && hit.symbol.javaPublicType
	}
	if key.domain == javaStaticCall || key.domain == javaConstructorCall {
		if i.javaStaticUncertain {
			return Symbol{}, false
		}
		// Prove uniqueness of both the imported owner and the member.
		// A duplicate class can be ambiguous even if it lacks the method.
		owner, ok := i.targets[declarationKey{"java-type", key.scope, ""}]
		if !ok || owner.duplicate || owner.symbol.javaStaticScope == "" {
			return Symbol{}, false
		}
		if key.domain == javaConstructorCall {
			constructor, ok := i.targets[declarationKey{"java-constructor", owner.symbol.javaStaticScope, key.name}]
			return constructor.symbol, ok && !constructor.duplicate && constructor.symbol.eligible
		}
		method, ok := i.targets[declarationKey{"java-method", owner.symbol.javaStaticScope, key.name}]
		return method.symbol, ok && !method.duplicate && method.symbol.javaStaticMethod
	}
	throughNamespace := key.domain == jsNamespaceMember
	if throughNamespace {
		key = i.jsNamespaceMemberOrigin(key)
	}
	key, throughStar := i.jsFollowStar(key)
	hit, ok := i.targets[key]
	return hit.symbol, ok && !hit.duplicate && hit.symbol.eligible &&
		(!(throughStar || throughNamespace) || hit.symbol.jsReexportable)
}
