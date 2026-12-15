package bijoyunicode

// Converter converts text between Bijoy and Unicode Bengali according to its immutable configuration.
// Converter instances are safe for concurrent use by multiple goroutines.
type Converter struct {
	cfg config
}

// NewConverter creates a new Converter configured with the provided functional options.
func NewConverter(opts ...Option) *Converter {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &Converter{cfg: cfg}
}

func (c *Converter) effectiveConfig() config {
	if c == nil {
		return defaultConfig()
	}
	return c.cfg
}

// BijoyToUnicode converts legacy Bijoy text to Unicode Bengali using the Converter's options.
func (c *Converter) BijoyToUnicode(input string) (string, error) {
	return convertWithConfig(input, BijoyToUnicodeDirection, c.effectiveConfig())
}

// UnicodeToBijoy converts Unicode Bengali text to Bijoy encoding using the Converter's options.
func (c *Converter) UnicodeToBijoy(input string) (string, error) {
	return convertWithConfig(input, UnicodeToBijoyDirection, c.effectiveConfig())
}

// Convert converts input in the given direction using the Converter's options.
func (c *Converter) Convert(input string, direction Direction) (string, error) {
	return convertWithConfig(input, direction, c.effectiveConfig())
}
