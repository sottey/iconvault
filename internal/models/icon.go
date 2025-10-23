package models

// Icon represents an icon in the database.
type Icon struct {
	ID          int64  `db:"id" json:"id"`
	Path        string `db:"path" json:"path"`
	Filename    string `db:"filename" json:"filename"`
	Extension   string `db:"extension" json:"extension"`
	Tags        string `db:"tags" json:"tags"`
	Description string `db:"description" json:"description"`
}
