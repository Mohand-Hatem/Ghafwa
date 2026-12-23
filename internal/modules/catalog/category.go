package catalog

import "time"

// Category groups products, for example mattresses or pillows.
type Category struct {
	ID        int       `json:"id"`
	NameEn    string    `json:"name_en"`
	NameAr    string    `json:"name_ar"`
	Slug      string    `json:"slug"`
	ImageURL  *string   `json:"image_url"`
	CreatedAt time.Time `json:"-"`
}
