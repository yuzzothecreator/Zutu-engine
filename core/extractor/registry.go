package extractor

// registry.go holds package-level convenience helpers around the default registry.

var defaultRegistry = NewRegistry()

// Default returns the process-wide extractor registry.
func Default() *Registry {
	return defaultRegistry
}

// Register adds an extractor to the default registry.
func Register(e Extractor) error {
	return defaultRegistry.Register(e)
}

// MustRegister registers an extractor or panics. Intended for plugin init().
func MustRegister(e Extractor) {
	if err := Register(e); err != nil {
		panic(err)
	}
}
