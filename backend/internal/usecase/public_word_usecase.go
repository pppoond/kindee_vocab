package usecase

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
)

const (
	publicWordCacheTTL     = 10 * time.Minute
	publicWordCacheMaxKeys = 64
	lookupCacheTTL         = 24 * time.Hour
	lookupCacheMaxKeys     = 2000
)

type PublicWordUsecase interface {
	GetTags() ([]model.PublicTag, error)
	GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error)
	LookupWord(rawWord string) (*model.WordLookupResult, error)
}

type cachedTags struct {
	data      []model.PublicTag
	expiresAt time.Time
}

type cachedWords struct {
	data      []model.PublicWord
	expiresAt time.Time
}

type cachedLookup struct {
	data      *model.WordLookupResult
	expiresAt time.Time
}

type publicWordUsecase struct {
	repo        repository.PublicWordRepository
	httpClient  *http.Client
	mu          sync.RWMutex
	tagsCache   *cachedTags
	wordsCache  map[string]cachedWords
	lookupCache map[string]cachedLookup
}

func NewPublicWordUsecase(repo repository.PublicWordRepository) PublicWordUsecase {
	return &publicWordUsecase{
		repo:        repo,
		httpClient:  &http.Client{Timeout: 5 * time.Second},
		wordsCache:  make(map[string]cachedWords),
		lookupCache: make(map[string]cachedLookup),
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

func normalizeLookupWord(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && r != '-' && r != '\''
	})
	return strings.Clone(strings.ToLower(s))
}

// buildLookupCandidates generates base-word candidates for common English inflections
func buildLookupCandidates(word string) []string {
	seen := map[string]bool{}
	var list []string
	add := func(w string) {
		w = strings.TrimSpace(w)
		if len(w) < 2 || seen[w] {
			return
		}
		seen[w] = true
		list = append(list, w)
	}

	add(word)

	// Handle possessive ('s)
	if strings.HasSuffix(word, "'s") || strings.HasSuffix(word, "’s") {
		add(strings.TrimSuffix(strings.TrimSuffix(word, "'s"), "’s"))
	}

	// Plurals & 3rd person singular
	if strings.HasSuffix(word, "ies") && len(word) > 4 {
		add(word[:len(word)-3] + "y")
	}
	if strings.HasSuffix(word, "es") && len(word) > 3 {
		add(word[:len(word)-2])
		add(word[:len(word)-1])
	}
	if strings.HasSuffix(word, "s") && len(word) > 3 && !strings.HasSuffix(word, "ss") {
		add(word[:len(word)-1])
	}

	// Past tense (-ed / -ied / doubled consonant)
	if strings.HasSuffix(word, "ied") && len(word) > 4 {
		add(word[:len(word)-3] + "y")
	}
	if strings.HasSuffix(word, "ed") && len(word) > 3 {
		stem := word[:len(word)-2]
		add(stem)
		add(stem + "e")
		if len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
			add(stem[:len(stem)-1])
		}
	}

	// Present participle (-ing / doubled consonant)
	if strings.HasSuffix(word, "ing") && len(word) > 4 {
		stem := word[:len(word)-3]
		add(stem)
		add(stem + "e")
		if len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
			add(stem[:len(stem)-1])
		}
	}

	// Comparatives & adverbs
	if strings.HasSuffix(word, "ly") && len(word) > 4 {
		add(word[:len(word)-2])
	}
	if strings.HasSuffix(word, "er") && len(word) > 4 {
		add(word[:len(word)-2])
		add(word[:len(word)-1])
	}
	if strings.HasSuffix(word, "est") && len(word) > 5 {
		add(word[:len(word)-3])
		add(word[:len(word)-2])
	}

	return list
}

func (u *publicWordUsecase) translateFallbackENToTH(word string) string {
	endpoint := "https://api.mymemory.translated.net/get?q=" + url.QueryEscape(word) + "&langpair=en|th"
	resp, err := u.httpClient.Get(endpoint)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if err != nil {
		return ""
	}

	var parsed struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ""
	}

	translated := strings.TrimSpace(parsed.ResponseData.TranslatedText)
	if translated == "" || strings.EqualFold(translated, word) {
		return ""
	}
	return translated
}

func (u *publicWordUsecase) LookupWord(rawWord string) (*model.WordLookupResult, error) {
	cleaned := normalizeLookupWord(rawWord)
	if cleaned == "" {
		return nil, fmt.Errorf("word is required")
	}

	now := time.Now()
	u.mu.RLock()
	cached, ok := u.lookupCache[cleaned]
	u.mu.RUnlock()
	if ok && now.Before(cached.expiresAt) && cached.data != nil {
		return cached.data, nil
	}

	var result *model.WordLookupResult

	// Layer 1: Look up in our 5,000+ public_word_bank (with inflection + irregular v2/v3 matching)
	candidates := buildLookupCandidates(cleaned)
	if found, err := u.repo.LookupWord(candidates); err == nil && found != nil {
		wType := ""
		if found.Type != nil {
			wType = *found.Type
		}
		ex := ""
		if found.Example != nil {
			ex = *found.Example
		}
		cefr := ""
		if found.CEFRLevel != nil {
			cefr = *found.CEFRLevel
		}
		result = &model.WordLookupResult{
			Word:      found.Word,
			Queried:   cleaned,
			Type:      wType,
			Meaning:   found.Meaning,
			Example:   ex,
			CEFRLevel: cefr,
			Source:    "word_bank",
		}
	}

	// Layer 2: Free EN -> TH translation fallback for words outside the 5,000 word bank
	if result == nil {
		meaning := u.translateFallbackENToTH(cleaned)
		if meaning != "" {
			result = &model.WordLookupResult{
				Word:    cleaned,
				Queried: cleaned,
				Type:    "",
				Meaning: meaning,
				Example: "",
				Source:  "translate",
			}
		} else {
			return &model.WordLookupResult{
				Word:    cleaned,
				Queried: cleaned,
				Meaning: "",
				Source:  "not_found",
			}, nil
		}
	}

	// Cache successful lookup in RAM
	u.mu.Lock()
	if len(u.lookupCache) >= lookupCacheMaxKeys {
		u.lookupCache = make(map[string]cachedLookup)
	}
	u.lookupCache[cleaned] = cachedLookup{
		data:      result,
		expiresAt: now.Add(lookupCacheTTL),
	}
	u.mu.Unlock()

	return result, nil
}
