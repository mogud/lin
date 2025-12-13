package diagnostic

import "errors"

var (
	// ErrNilRenderDevice is returned when a nil RenderDevice is provided.
	ErrNilRenderDevice = errors.New("render device cannot be nil")
	// ErrNilSource is returned when a nil Source is provided.
	ErrNilSource = errors.New("source cannot be nil")
	// ErrInvalidLocation is returned when a Location is invalid.
	ErrInvalidLocation = errors.New("invalid location")
	// ErrNilDiagnostic is returned when a nil Diagnostic is provided.
	ErrNilDiagnostic = errors.New("diagnostic cannot be nil")
)
