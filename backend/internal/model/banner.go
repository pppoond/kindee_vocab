package model

type Banner struct {
	ID       string  `gorm:"column:id" json:"id"`
	Title    string  `gorm:"column:title" json:"title"`
	ImageURL string  `gorm:"column:image_url" json:"image_url"`
	LinkURL  *string `gorm:"column:link_url" json:"link_url"`
	Position string  `gorm:"column:position" json:"position"`
	IsActive bool    `gorm:"column:is_active" json:"is_active"`
}

func (Banner) TableName() string {
	return "banners"
}
