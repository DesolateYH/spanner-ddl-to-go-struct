package processor

import "github.com/pkg/errors"

var (
	OperatorWasNotFoundError     = errors.New("operator was not found")
	SpannerTableWasNotFoundError = errors.New("spanner table was not found")
)
