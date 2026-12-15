package bijoyunicode

// Direction specifies the text conversion direction.
type Direction int

const (
	// BijoyToUnicodeDirection converts legacy Bijoy (ANSI/SutonnyMJ) text to Unicode Bengali.
	BijoyToUnicodeDirection Direction = iota
	// UnicodeToBijoyDirection converts Unicode Bengali text to legacy Bijoy encoding.
	UnicodeToBijoyDirection
)

// String returns a human-readable name for the conversion direction.
func (d Direction) String() string {
	switch d {
	case BijoyToUnicodeDirection:
		return "bijoy-to-unicode"
	case UnicodeToBijoyDirection:
		return "unicode-to-bijoy"
	default:
		return "unknown"
	}
}

// IsValid reports whether d is a supported conversion direction.
func (d Direction) IsValid() bool {
	return d == BijoyToUnicodeDirection || d == UnicodeToBijoyDirection
}

// BijoyVariant selects the legacy Bijoy encoding variant.
type BijoyVariant int

const (
	// BijoyAuto accepts both Bijoy 52 and classic SutonnyMJ/Bijoy 2000 glyphs on decode,
	// and defaults to modern Bijoy 52 codes on encode.
	BijoyAuto BijoyVariant = iota
	// Bijoy52 targets modern Bijoy 52 / SutonnyMJ conventions (e.g. ÿ, æ, ø, Ð, šÍ).
	Bijoy52
	// SutonnyMJ targets classic Bijoy 2000 / SutonnyMJ conventions (e.g. ¶, “, ¬, Ê, š—).
	SutonnyMJ
)

// String returns a human-readable name for the Bijoy variant.
func (v BijoyVariant) String() string {
	switch v {
	case BijoyAuto:
		return "auto"
	case Bijoy52:
		return "bijoy52"
	case SutonnyMJ:
		return "sutonny-mj"
	default:
		return "unknown"
	}
}

// IsValid reports whether v is a supported Bijoy variant.
func (v BijoyVariant) IsValid() bool {
	return v >= BijoyAuto && v <= SutonnyMJ
}

type config struct {
	strictMode bool
	normalize  bool
	variant    BijoyVariant
}

func defaultConfig() config {
	return config{
		strictMode: false,
		normalize:  false,
		variant:    BijoyAuto,
	}
}

func (c config) validate() error {
	if !c.variant.IsValid() {
		return ErrInvalidVariant
	}
	return nil
}

// Option configures a Converter instance.
type Option func(*config)

// WithStrictMode enables or disables strict error reporting on unrecognized sequences.
func WithStrictMode(enabled bool) Option {
	return func(c *config) {
		c.strictMode = enabled
	}
}

// WithNormalization enables or disables Bengali normalization during conversion.
func WithNormalization(enabled bool) Option {
	return func(c *config) {
		c.normalize = enabled
	}
}

// WithVariant sets the Bijoy encoding variant used by the Converter.
func WithVariant(variant BijoyVariant) Option {
	return func(c *config) {
		c.variant = variant
	}
}
