package codeintel

import "strings"

// pyClass is what a module-level class states. It is shared with the parse
// cache and never mutated after extraction.
type pyClass struct {
	name    string
	loc     Location
	opaque  bool // Decorator, keyword or computed base: it may be replaced.
	methods map[string]Location
	bases   []pyUse
	patched map[string]bool // Attributes set through self or cls.
	dynamic bool            // Attributes set under computed names.

	constructs      bool // __new__ may return anything.
	intercepts      bool // __getattr__ or __getattribute__.
	hooksSubclasses bool // __init_subclass__ may replace their members.
}

func (c *pyClass) patch(name string) {
	if c.patched == nil {
		c.patched = make(map[string]bool)
	}
	c.patched[name] = true
}

func (c *pyClass) symbol() *Symbol {
	return &Symbol{Location: c.loc, Name: c.name, Kind: "class", Language: "python"}
}

// pyBuiltins are the names of the builtins module that a module may rebind.
var pyBuiltins = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`abs aiter all anext any ascii bin bool breakpoint bytearray bytes callable chr
		classmethod compile complex delattr dict dir divmod enumerate eval exec filter float format frozenset getattr
		globals hasattr hash help hex id input int isinstance issubclass iter len list locals map max memoryview min
		next object oct open ord pow print property range repr reversed round set setattr slice sorted staticmethod
		str sum super tuple type vars zip __import__ ArithmeticError AssertionError AttributeError BaseException
		BaseExceptionGroup BlockingIOError BrokenPipeError BufferError BytesWarning ChildProcessError
		ConnectionAbortedError ConnectionError ConnectionRefusedError ConnectionResetError DeprecationWarning EOFError
		Ellipsis EncodingWarning EnvironmentError Exception ExceptionGroup False FileExistsError FileNotFoundError
		FloatingPointError FutureWarning GeneratorExit IOError ImportError ImportWarning IndentationError IndexError
		InterruptedError IsADirectoryError KeyError KeyboardInterrupt LookupError MemoryError ModuleNotFoundError
		NameError None NotADirectoryError NotImplemented NotImplementedError OSError OverflowError
		PendingDeprecationWarning PermissionError ProcessLookupError PythonFinalizationError RecursionError
		ReferenceError ResourceWarning RuntimeError RuntimeWarning StopAsyncIteration StopIteration SyntaxError
		SyntaxWarning SystemError SystemExit TabError TimeoutError True TypeError UnboundLocalError
		UnicodeDecodeError UnicodeEncodeError UnicodeError UnicodeTranslateError UnicodeWarning UserWarning
		ValueError Warning ZeroDivisionError`) {
		names[name] = true
	}
	return names
}()

// pyPlainBases are builtin bases that add no behavior to attribute lookup or
// construction.
var pyPlainBases = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`object BaseException Exception ArithmeticError AssertionError AttributeError
		ConnectionError EOFError ImportError IndexError IOError KeyError LookupError NotImplementedError OSError
		OverflowError PermissionError RuntimeError StopIteration TimeoutError TypeError ValueError Warning
		UserWarning DeprecationWarning`) {
		names[name] = true
	}
	return names
}()

// pyTraits is what a class and its bases allow to be proven.
type pyTraits struct {
	known      bool // Every base is a repository class without surprises.
	construct  bool
	methods    bool
	subclasses bool       // Subclasses keep their members.
	ancestors  []*pyClass // The class itself first.
}

// maxPyAncestors bounds how many classes one lookup may consult.
const maxPyAncestors = 32

func (s *pySnapshot) classTraits(c *pyClass) *pyTraits {
	if t := s.traits[c]; t != nil {
		return t
	}
	t := &pyTraits{}
	s.traits[c] = t // A cycle of bases proves nothing.
	if c.opaque {
		return t
	}
	full := pyTraits{known: true, construct: !c.constructs && !c.patched["__new__"],
		methods:    !c.intercepts && !c.dynamic && !s.patchedClasses[c],
		subclasses: !c.hooksSubclasses, ancestors: []*pyClass{c}}
	seen := map[*pyClass]bool{c: true}
	for _, base := range c.bases {
		value := s.evaluate(c.loc.Path, &base)
		if value.class == nil {
			return t
		}
		parent := s.classTraits(value.class)
		if !parent.known {
			return t
		}
		full.construct = full.construct && parent.construct
		full.methods = full.methods && parent.methods && parent.subclasses
		full.subclasses = full.subclasses && parent.subclasses
		for _, ancestor := range parent.ancestors {
			if !seen[ancestor] {
				seen[ancestor] = true
				full.ancestors = append(full.ancestors, ancestor)
			}
		}
		if len(full.ancestors) > maxPyAncestors {
			return t
		}
	}
	*t = full
	return t
}

// method finds a method declared on the class itself.
func (s *pySnapshot) method(c *pyClass, name string) *Symbol {
	loc, declared := c.methods[name]
	private := strings.HasPrefix(name, "__") && !strings.HasSuffix(name, "__")
	if !declared || private || s.patched[name] || s.patchedModules[pyRef{file: c.loc.Path}.key()] {
		return nil
	}
	traits := s.classTraits(c)
	if !traits.methods {
		return nil
	}
	for _, ancestor := range traits.ancestors {
		if ancestor.patched[name] {
			return nil
		}
	}
	return &Symbol{Location: loc, Name: name, Kind: "function", Language: "python"}
}

// constructs reports whether calling c is known to return one of its
// instances. An assigned __new__ cannot be traced to its class.
func (s *pySnapshot) constructs(c *pyClass) bool {
	return !s.patched["__new__"] && s.classTraits(c).construct
}

// destination is the declaration a use reaches, if it is proven.
func (s *pySnapshot) destination(file string, use *pyUse) *Symbol {
	if use.variable != "" && s.patched[use.variable] {
		return nil
	}
	value := s.evaluate(file, use)
	switch {
	case use.typeUse:
		if value.class != nil {
			return value.class.symbol()
		}
	case use.member != "":
		if value.class != nil && (!use.constructed || s.constructs(value.class)) {
			return s.method(value.class, use.member)
		}
	case value.class != nil:
		if s.constructs(value.class) {
			return value.class.symbol()
		}
	default:
		return value.function
	}
	return nil
}
