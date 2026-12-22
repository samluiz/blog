package pagination

import (
	"errors"
	"math"
)

type Pagination struct {
	Page    int
	Size    int
	OrderBy string
	SortBy  string
}

// validate checks pagination bounds and returns totalPages.
func (p *Pagination) validate(totalItems int) (int, error) {
	if p.Size <= 0 {
		return 0, ErrSizeOutOfRange
	}
	if p.Page < 0 {
		return 0, ErrPageOutOfRange
	}
	if totalItems < 0 {
		totalItems = 0
	}
	totalPages := int(math.Ceil(float64(totalItems) / float64(p.Size)))
	if totalPages == 0 && p.Page > 1 {
		return totalPages, ErrPageOutOfRange
	}
	if totalPages > 0 && p.Page > totalPages {
		return totalPages, ErrPageOutOfRange
	}
	return totalPages, nil
}

// GetValues validates the pagination settings and returns
// offset, limit, totalPages, orderBy, sortBy, and any validation error.
func (p *Pagination) GetValues(totalItems int) (int, int, int, string, string, error) {
	totalPages, err := p.validate(totalItems)
	if err != nil {
		return 0, 0, totalPages, "", "", err
	}

	limit := p.Size
	var offset int
	if p.Page > 0 {
		offset = (p.Page - 1) * limit
	}

	orderBy := p.OrderBy
	if orderBy == "" {
		orderBy = "id"
	}

	sortBy := p.SortBy
	if sortBy == "" {
		sortBy = "ASC"
	}

	return offset, limit, totalPages, orderBy, sortBy, nil
}

var (
	ErrPageOutOfRange = errors.New("Page out of range.")
	ErrSizeOutOfRange = errors.New("Size out of range.")
)
