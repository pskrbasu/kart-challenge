package coupon

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrNoSources = errors.New("no coupon sources configured")
)

type Validator struct {
	sources []string
	mu      sync.RWMutex
	cache   map[string]int // code -> count of files containing it
}

func NewValidator(paths []string) *Validator {
	return &Validator{sources: paths, cache: make(map[string]int)}
}

// IsValid returns true if code length is 8-10 and found in at least two sources.
func (v *Validator) IsValid(code string) (bool, error) {
	l := len(code)
	if l < 8 || l > 10 {
		return false, nil
	}
	if len(v.sources) == 0 {
		return false, ErrNoSources
	}

	v.mu.RLock()
	if cnt, ok := v.cache[code]; ok {
		v.mu.RUnlock()
		return cnt >= 2, nil
	}
	v.mu.RUnlock()

	count := 0
	for _, p := range v.sources {
		ok, err := searchInGzipFile(p, code)
		if err != nil {
			return false, err
		}
		if ok {
			count++
			if count >= 2 {
				break
			}
		}
	}

	v.mu.Lock()
	v.cache[code] = count
	v.mu.Unlock()

	return count >= 2, nil
}

// Normalize can be used by callers if they prefer a case-insensitive policy.
func Normalize(code string) string {
	return strings.TrimSpace(code)
}
