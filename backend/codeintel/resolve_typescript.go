package codeintel

import (
	"context"
	"strings"
)

const (
	// tsModuleKind carries the type facts of a file through the parse cache.
	tsModuleKind = "typescript-module"
	// tsTypeDomain keys type declarations, apart from the value namespace.
	tsTypeDomain = "ts-type"
)

// tsModule holds what a TypeScript file declares, imports and exports in the
// type namespace. It is shared with the parse cache and never mutated.
type tsModule struct {
	declarations map[string]int  // Top-level type namespace bindings.
	types        map[string]bool // Names with a destination declaration.
	shadowed     map[string]bool // Also bound by a nested type scope.
	imports      map[string]tsBinding
	exports      map[string]tsBinding // By outward name.
	stars        []tsBinding
	uncertain    bool
}

// tsBinding names a slot of another module, or a local name when module is "".
type tsBinding struct {
	module, name string
	typeOnly     bool
	duplicate    bool
}

type tsUseKind uint8

const (
	tsTypeUse     tsUseKind = iota + 1
	tsBaseUse               // `class B extends A` reads the value A.
	tsReceiverUse           // `x.method()` through the static type of x.
)

// tsUse is an occurrence waiting for the whole snapshot.
type tsUse struct {
	kind   tsUseKind
	name   string // Type name, possibly "namespace.Name". Empty never resolves.
	value  bool   // The name is read as a value, so type-only paths do not count.
	method string
}

type tsSnapshot struct {
	modules map[string]*tsModule
	files   map[string]bool
}

func (s tsSnapshot) module(specifier string) (string, *tsModule) {
	if pending, marked := strings.CutPrefix(specifier, tsPendingSpecifier); marked {
		specifier = tsSpecifierFile(pending, s.files)
	}
	return specifier, s.modules[specifier]
}

// lookup finds the declaration that name denotes inside file.
func (s tsSnapshot) lookup(file, name string, value bool) (declarationKey, bool) {
	m := s.modules[file]
	if m == nil {
		return declarationKey{}, false
	}
	head, member, qualified := strings.Cut(name, ".")
	if m.shadowed[head] || m.declarations[head] != 1 {
		return declarationKey{}, false
	}
	imported, isImport := m.imports[head]
	switch {
	case qualified:
		if !isImport || imported.name != "*" || (value && imported.typeOnly) || strings.Contains(member, ".") {
			return declarationKey{}, false
		}
		module, _ := s.module(imported.module)
		key, _, ok := s.export(module, member, value, map[[2]string]bool{})
		return key, ok && key.domain != ""
	case m.types[head]:
		return declarationKey{tsTypeDomain, file, head}, true
	case isImport && !(value && imported.typeOnly):
		module, _ := s.module(imported.module)
		key, _, ok := s.export(module, imported.name, value, map[[2]string]bool{})
		return key, ok && key.domain != ""
	}
	return declarationKey{}, false
}

// export follows the outward name of a module. found reports that the module
// provides the name at all; ok is false when that cannot be decided.
func (s tsSnapshot) export(file, name string, value bool, seen map[[2]string]bool) (key declarationKey, found, ok bool) {
	m := s.modules[file]
	if m == nil || m.uncertain || len(seen) >= 256 {
		return declarationKey{}, false, false
	}
	if seen[[2]string{file, name}] {
		return declarationKey{}, false, true
	}
	seen[[2]string{file, name}] = true
	if slot, explicit := m.exports[name]; explicit {
		if slot.duplicate || (value && slot.typeOnly) || slot.name == "*" {
			return declarationKey{}, true, false
		}
		if slot.module == "" {
			if imported, isImport := m.imports[slot.name]; isImport {
				if m.declarations[slot.name] != 1 || imported.name == "*" || (value && imported.typeOnly) {
					return declarationKey{}, true, false
				}
				slot = imported
			} else if m.types[slot.name] && m.declarations[slot.name] == 1 {
				return declarationKey{tsTypeDomain, file, slot.name}, true, true
			} else {
				return declarationKey{}, true, true // Not a type destination.
			}
		}
		module, _ := s.module(slot.module)
		key, _, ok = s.export(module, slot.name, value, seen)
		return key, true, ok
	}
	if name == "default" {
		return declarationKey{}, false, true
	}
	for _, star := range m.stars {
		module, _ := s.module(star.module)
		next, provides, decided := s.export(module, name, value, seen)
		if !decided || (provides && value && star.typeOnly) || (provides && found && (next != key || next.domain == "")) {
			return declarationKey{}, true, false
		}
		if provides {
			key, found = next, true
		}
	}
	return key, found, true
}

// resolveTypeScript gives type uses and typed receivers their destinations.
func (i *Index) resolveTypeScript(ctx context.Context, files map[string]bool) error {
	snapshot := tsSnapshot{i.tsModules, files}
	for pos := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[pos]
		use := ref.ts
		if use == nil {
			continue
		}
		ref.key, ref.jsClass = declarationKey{}, declarationKey{}
		key, ok := snapshot.lookup(ref.Path, use.name, use.value)
		if !ok {
			continue
		}
		hit, ok := i.targets[key]
		if !ok || hit.duplicate {
			continue
		}
		class := hit.symbol.jsClassScope
		switch {
		case use.kind == tsTypeUse, use.kind == tsBaseUse && hit.symbol.Kind == "class":
			ref.key = key
		case use.kind == tsReceiverUse && class != "":
			ref.key = declarationKey{jsInstanceMethod, class, use.method}
		}
	}
	return nil
}
