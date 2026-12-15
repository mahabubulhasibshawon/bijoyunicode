package bijoyunicode

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidUTF8 indicates that the input string contains invalid UTF-8 byte sequences.
	ErrInvalidUTF8 = errors.New("bijoyunicode: invalid UTF-8 input")

	// ErrInvalidDirection indicates an unsupported conversion direction.
	ErrInvalidDirection = errors.New("bijoyunicode: unsupported conversion direction")

	// ErrInvalidVariant indicates an unsupported Bijoy encoding variant.
	ErrInvalidVariant = errors.New("bijoyunicode: unsupported Bijoy variant")

	// ErrUnrecognizedSequence indicates an unconvertible character or sequence in strict mode.
	ErrUnrecognizedSequence = errors.New("bijoyunicode: unrecognized character or sequence")
)

// ConversionError provides structured context when conversion fails.
type ConversionError struct {
	Op       string
	Position int
	Sequence string
	Err      error
}

// Error implements the error interface.
func (e *ConversionError) Error() string {
	if e.Sequence != "" {
		return fmt.Sprintf("%s at byte %d (%q): %v", e.Op, e.Position, e.Sequence, e.Err)
	}
	if e.Position >= 0 {
		return fmt.Sprintf("%s at byte %d: %v", e.Op, e.Position, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

// Unwrap returns the underlying sentinel error for errors.Is/errors.As matching.
func (e *ConversionError) Unwrap() error {
	return e.Err
}
