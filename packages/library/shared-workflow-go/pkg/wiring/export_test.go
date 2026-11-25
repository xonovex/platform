package wiring

// The external tests reach the unexported steps that take their ports as
// values; Open, OpenFamily and DefaultSchemas bind the host disk and belong to
// the integration parity test.
var (
	OpenWith       = open
	OpenFamilyWith = openFamily
	RegistryOf     = registry
)
