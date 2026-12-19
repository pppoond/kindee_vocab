package model

import (
	"math"
	"time"

	"github.com/google/uuid"
)

type UserSetting struct {
	ID                uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex;column:user_id" json:"user_id"`
	Role              string     `gorm:"type:text;not null;default:'user';column:role" json:"role"`
	WordSortOrder     string     `gorm:"type:text;default:'newest';column:word_sort_order" json:"word_sort_order"`
	DisplayName       *string    `gorm:"type:text;column:display_name" json:"display_name"`
	AvatarID          string     `gorm:"type:text;not null;default:'knight';column:avatar_id" json:"avatar_id"`
	ShowOnLeaderboard bool       `gorm:"type:boolean;not null;default:true;column:show_on_leaderboard" json:"show_on_leaderboard"`
	XP                int        `gorm:"type:integer;not null;default:0;column:xp" json:"xp"`
	CurrentStreak     int        `gorm:"type:integer;not null;default:0;column:current_streak" json:"current_streak"`
	LongestStreak     int        `gorm:"type:integer;not null;default:0;column:longest_streak" json:"longest_streak"`
	LastPlayedDate    *time.Time `gorm:"type:date;column:last_played_date" json:"last_played_date"`
	CreatedAt         time.Time  `gorm:"type:timestamptz;default:now();column:created_at" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"type:timestamptz;default:now();column:updated_at" json:"updated_at"`
}

func (UserSetting) TableName() string {
	return "user_settings"
}

type AvatarOption struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Image         string `json:"image"`
	RequiredLevel int    `json:"required_level"`
	Unlocked      bool   `json:"unlocked"`
}

type UserProfile struct {
	UserID            string         `json:"user_id"`
	DisplayName       string         `json:"display_name"`
	AvatarID          string         `json:"avatar_id"`
	ShowOnLeaderboard bool           `json:"show_on_leaderboard"`
	XP                int            `json:"xp"`
	Level             int            `json:"level"`
	CurrentLevelXP    int            `json:"current_level_xp"`
	NextLevelXP       int            `json:"next_level_xp"`
	CurrentStreak     int            `json:"current_streak"`
	LongestStreak     int            `json:"longest_streak"`
	Avatars           []AvatarOption `json:"avatars"`
}

type LeaderboardEntry struct {
	Rank          int    `gorm:"column:rank" json:"rank"`
	UserID        string `gorm:"column:user_id" json:"user_id"`
	DisplayName   string `gorm:"column:display_name" json:"display_name"`
	AvatarID      string `gorm:"column:avatar_id" json:"avatar_id"`
	WeeklyCorrect int    `gorm:"column:weekly_correct" json:"weekly_correct"`
	WeeklyGames   int    `gorm:"column:weekly_games" json:"weekly_games"`
	XP            int    `gorm:"column:xp" json:"xp"`
	Level         int    `gorm:"-" json:"level"`
	CurrentStreak int    `gorm:"column:current_streak" json:"current_streak"`
}

// CalculateLevel converts total XP into an RPG level (Lv.1 = 0, Lv.2 = 100, Lv.3 = 400, Lv.4 = 900, ...).
func CalculateLevel(xp int) (level int, currentFloorXP int, nextLevelXP int) {
	if xp < 0 {
		xp = 0
	}
	level = 1 + int(math.Floor(math.Sqrt(float64(xp)/100.0)))
	currentFloorXP = (level - 1) * (level - 1) * 100
	nextLevelXP = level * level * 100
	return level, currentFloorXP, nextLevelXP
}

func GetAvatarCatalog(level int) []AvatarOption {
	catalog := []AvatarOption{
		{ID: "knight", Name: "Kindee Elf", Image: "/assets/logos/logo.png", RequiredLevel: 1},
		{ID: "soldier", Name: "Shield Knight", Image: "/assets/pages/home/soldier.png", RequiredLevel: 2},
		{ID: "mage", Name: "Scholar Mage", Image: "/assets/pages/home/mage_writing.png", RequiredLevel: 3},
		{ID: "hero_red", Name: "Crimson Hero", Image: "/assets/pages/home/hero_red.png", RequiredLevel: 5},
		{ID: "mini_boss", Name: "Imp Challenger", Image: "/assets/pages/home/mini_boss.png", RequiredLevel: 8},
		{ID: "demon", Name: "Demon Lord", Image: "/assets/pages/home/demon_load_black.png", RequiredLevel: 10},
	}
	for i := range catalog {
		catalog[i].Unlocked = level >= catalog[i].RequiredLevel
	}
	return catalog
}
