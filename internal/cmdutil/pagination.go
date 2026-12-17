package cmdutil

import (
	"fmt"
	"tmeet/internal/exception"
)

// Pagination query field names.
const (
	// PageSizeMaxMeetings page size max meetings
	PageSizeMaxMeetings = 30
	// PageSizeMaxRecords page size max records
	PageSizeMaxRecords = 30
	// PageSizeMaxReports page size max reports
	PageSizeMaxReports = 100

	// PageTypeToken page type token
	PageTypeToken = 1
)

// ClampingPageSize clamping page size.
// It returns the effective page size together with an optional hint that is
// non-empty only when the requested value was clamped. The hint is returned
// instead of being printed so that the caller can decide how (and whether) to
// surface it, e.g. through output.WithHints.
func ClampingPageSize(pageSize, maxPageSize int) (int, string, error) {
	if pageSize < 1 {
		return 0, "", exception.InvalidArgsError.With(
			"illegal page size, must larger equal than 1 and less equal than %d", maxPageSize)
	}
	if pageSize > maxPageSize {
		return maxPageSize, fmt.Sprintf("page-size clamped to %d (valid range: 1~%d)", maxPageSize, maxPageSize), nil
	}
	return pageSize, "", nil
}
