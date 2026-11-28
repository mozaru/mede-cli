package shared

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/mozaru/mede-cli/locales"
)

type I18nManager struct {
	mu           sync.RWMutex
	currentLang  string
	translations map[string]map[string]string
	listeners    []func(string)
}

var defaultI18n = newI18nManager()

func newI18nManager() *I18nManager {
	m := &I18nManager{
		currentLang:  "pt-BR",
		translations: make(map[string]map[string]string),
	}
	m.loadEmbedded()
	return m
}

func (m *I18nManager) loadEmbedded() {
	entries, err := fs.ReadDir(locales.FS, ".")
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		langName := strings.ToLower(entry.Name())
		data, err := fs.ReadFile(locales.FS, entry.Name()+"/messages.json")
		if err != nil {
			continue
		}
		var dict map[string]string
		if err := json.Unmarshal(data, &dict); err != nil {
			continue
		}
		m.translations[langName] = dict
		if len(langName) >= 2 {
			prefix := langName[:2]
			if _, exists := m.translations[prefix]; !exists {
				m.translations[prefix] = dict
			}
		}
	}
}

func SetLanguage(lang string) {
	defaultI18n.SetLanguage(lang)
}

func (m *I18nManager) SetLanguage(lang string) {
	clean := strings.TrimSpace(lang)
	if clean == "" {
		return
	}
	m.mu.Lock()
	changed := m.currentLang != clean
	m.currentLang = clean
	listeners := append([]func(string){}, m.listeners...)
	m.mu.Unlock()

	if changed {
		for _, cb := range listeners {
			cb(clean)
		}
	}
}

func Language() string {
	return defaultI18n.Language()
}

func (m *I18nManager) Language() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentLang
}

func OnLanguageChange(cb func(string)) {
	defaultI18n.OnLanguageChange(cb)
}

func (m *I18nManager) OnLanguageChange(cb func(string)) {
	m.mu.Lock()
	m.listeners = append(m.listeners, cb)
	lang := m.currentLang
	m.mu.Unlock()
	cb(lang)
}

func T(key string, args ...any) string {
	return defaultI18n.T(key, args...)
}

func (m *I18nManager) T(key string, args ...any) string {
	m.mu.RLock()
	lang := strings.ToLower(m.currentLang)
	dict := m.translations[lang]
	if dict == nil && len(lang) >= 2 {
		dict = m.translations[lang[:2]]
	}
	var val string
	if dict != nil {
		val = dict[key]
	}
	if val == "" {
		for _, fb := range []string{"pt-br", "pt", "en-us", "en"} {
			if d := m.translations[fb]; d != nil && d[key] != "" {
				val = d[key]
				break
			}
		}
	}
	m.mu.RUnlock()

	if val == "" {
		val = key
	}
	for i, arg := range args {
		val = strings.ReplaceAll(val, fmt.Sprintf("{%d}", i), fmt.Sprint(arg))
	}
	return val
}

func AvailableLanguages() []string {
	defaultI18n.mu.RLock()
	defer defaultI18n.mu.RUnlock()
	var out []string
	for k := range defaultI18n.translations {
		if strings.Contains(k, "-") {
			out = append(out, k)
		}
	}
	return out
}
