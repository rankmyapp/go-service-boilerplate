package export

import (
	"strings"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
)

// ErrUnsupported is returned for a format/source pair without a strategy.
var ErrUnsupported = apperr.New(apperr.KindInvalid, "unsupported format/source combination")

// Service picks and runs export strategies.
type Service struct {
	strategies map[Key]Strategy
}

// NewService creates the service with the given strategies.
func NewService(strategies map[Key]Strategy) *Service {
	return &Service{strategies: strategies}
}

// Prepare validates req and returns the file to stream.
func (s *Service) Prepare(req Request) (*File, error) {
	req.Format = Format(strings.ToLower(string(req.Format)))
	req.SourceType = Source(strings.ToLower(string(req.SourceType)))
	st, ok := s.strategies[Key{Format: req.Format, Source: req.SourceType}]
	if !ok {
		return nil, ErrUnsupported
	}
	f, err := st.Prepare(req)
	if err != nil {
		return nil, err
	}
	f.Name = SafeFileName(f.Name)
	return f, nil
}

// SafeFileName keeps only letters, digits, '.', '-' and '_' and drops any
// path, so the name is safe inside Content-Disposition.
func SafeFileName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	out := strings.TrimLeft(b.String(), ".")
	if out == "" {
		return "export"
	}
	return out
}
