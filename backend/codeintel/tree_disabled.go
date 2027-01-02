//go:build !gotreesitter_no_copyleft

package codeintel

// An untagged build must not link the grammar runtime's unrelated scanners.
func treeParserFor(string) extract { return nil }
