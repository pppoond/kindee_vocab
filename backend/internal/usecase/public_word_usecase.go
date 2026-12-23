package usecase

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
)

const (
	publicWordCacheTTL     = 10 * time.Minute
	publicWordCacheMaxKeys = 64
)

type PublicWordUsecase interface {
	GetTags() ([]model.PublicTag, error)
	GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error)
}

type cachedTags struct {
	data      []model.PublicTag
	expiresAt time.Time
}

type cachedWords struct {
	data      []model.PublicWord
	expiresAt time.Time
}

type publicWordUsecase struct {
	repo       repository.PublicWordRepository
	mu         sync.RWMutex
	tagsCache  *cachedTags
	wordsCache map[string]cachedWords
}

func NewPublicWordUsecase(repo repository.PublicWordRepository) PublicWordUsecase {
	return &publicWordUsecase{
		repo:       repo,
		wordsCache: make(map[string]cachedWords),
	}
}

func (u *publicWordUsecase) GetTags() ([]model.PublicTag, error) {
	now := time.Now()

	u.mu.RLock()
	cached := u.tagsCache
	u.mu.RUnlock()

	if cached != nil && now.Before(cached.expiresAt) {
		return cached.data, nil
	}

	tags, err := u.repo.GetTags()
	if err != nil {
		// Serve stale cache if DB temporarily fails
		if cached != nil && len(cached.data) > 0 {
			return cached.data, nil
		}
		return nil, err
	}

	if len(tags) > 0 {
		u.mu.Lock()
		u.tagsCache = &cachedTags{
			data:      tags,
			expiresAt: now.Add(publicWordCacheTTL),
		}
		u.mu.Unlock()
	}

	return tags, nil
}

func (u *publicWordUsecase) GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error) {
	key := fmt.Sprintf("%s|%t|%s|%d",
		strings.ToLower(strings.TrimSpace(category)),
		hasV2V3,
		strings.ToUpper(strings.TrimSpace(cefrLevel)),
		limit,
	)
	now := time.Now()

	u.mu.RLock()
	entry, ok := u.wordsCache[key]
	u.mu.RUnlock()

	if ok && now.Before(entry.expiresAt) {
		return entry.data, nil
	}

	words, err := u.repo.GetWords(category, hasV2V3, cefrLevel, limit)
	if err != nil {
		// Serve stale cache if DB temporarily fails
		if ok && len(entry.data) > 0 {
			return entry.data, nil
		}
		return nil, err
	}

	// Only cache non-empty responses so empty glitches are never cached
	if len(words) > 0 {
		u.mu.Lock()
		if len(u.wordsCache) >= publicWordCacheMaxKeys {
			// Evict expired entries first, or reset map if still full
			for k, v := range u.wordsCache {
				if now.After(v.expiresAt) {
					delete(u.wordsCache, k)
				}
			}
			if len(u.wordsCache) >= publicWordCacheMaxKeys {
				u.wordsCache = make(map[string]cachedWords)
			}
		}
		u.wordsCache[key] = cachedWords{
			data:      words,
			expiresAt: now.Add(publicWordCacheTTL),
		}
		u.mu.Unlock()
	}

	return words, nil
}
