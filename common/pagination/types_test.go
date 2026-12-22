package pagination

import "testing"

func TestPaginationZeroSize(t *testing.T) {
	p := Pagination{Page: 1, Size: 0}
	if _, _, _, _, _, err := p.GetValues(10); err != ErrSizeOutOfRange {
		t.Fatalf("expected ErrSizeOutOfRange, got %v", err)
	}
}

func TestPaginationNegativeValues(t *testing.T) {
	p := Pagination{Page: -1, Size: 10}
	if _, _, _, _, _, err := p.GetValues(10); err != ErrPageOutOfRange {
		t.Fatalf("expected ErrPageOutOfRange, got %v", err)
	}
	p = Pagination{Page: 1, Size: -5}
	if _, _, _, _, _, err := p.GetValues(10); err != ErrSizeOutOfRange {
		t.Fatalf("expected ErrSizeOutOfRange, got %v", err)
	}
}

func TestPaginationValidValues(t *testing.T) {
	p := Pagination{Page: 2, Size: 10}
	offset, limit, totalPages, orderBy, sortBy, err := p.GetValues(25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if offset != 10 || limit != 10 || totalPages != 3 {
		t.Fatalf("unexpected pagination values: offset=%d limit=%d totalPages=%d", offset, limit, totalPages)
	}
	if orderBy != "id" || sortBy != "ASC" {
		t.Fatalf("unexpected defaults: orderBy=%s sortBy=%s", orderBy, sortBy)
	}
}
