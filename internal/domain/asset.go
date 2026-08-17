package domain

import "time"

type Asset struct {
	ID, Name, MediaType, License, ReplacementID string
	LicenseExpiresAt                            time.Time
	Width, Height                               int
}

func (a Asset) Available(at time.Time) bool { return a.License != "" && a.LicenseExpiresAt.After(at) }

type CropPreview struct {
	AssetID             string
	X, Y, Width, Height int
	GeneratedAt         time.Time
}

func (a Asset) Preview(x, y, w, h int, now time.Time) (CropPreview, error) {
	if x < 0 || y < 0 || w <= 0 || h <= 0 || x+w > a.Width || y+h > a.Height {
		return CropPreview{}, errorsNew("crop is outside asset")
	}
	return CropPreview{a.ID, x, y, w, h, now}, nil
}
func errorsNew(s string) error { return &domainError{s} }

type domainError struct{ s string }

func (e *domainError) Error() string { return e.s }
