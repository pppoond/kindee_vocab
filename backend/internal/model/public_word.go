package model

type PublicTag struct {
	Name string `gorm:"column:name" json:"name"`
}

func (PublicTag) TableName() string {
	return "public_tags"
}

type PublicWord struct {
	ID        string  `gorm:"column:id" json:"id"`
	Word      string  `gorm:"column:word" json:"word"`
	Type      *string `gorm:"column:type" json:"type"`
	Meaning   string  `gorm:"column:meaning" json:"meaning"`
	V2        *string `gorm:"column:v2" json:"v2"`
	V3        *string `gorm:"column:v3" json:"v3"`
	Example   *string `gorm:"column:example" json:"example"`
	Category  string  `gorm:"column:category" json:"category"`
	CEFRLevel *string `gorm:"column:cefr_level" json:"cefr_level"`
}

func (PublicWord) TableName() string {
	return "public_word_bank"
}

type WordLookupResult struct {
	Word      string `json:"word"`
	Queried   string `json:"queried"`
	Type      string `json:"type"`
	Meaning   string `json:"meaning"`
	Example   string `json:"example"`
	CEFRLevel string `json:"cefr_level,omitempty"`
	Source    string `json:"source"`
}
