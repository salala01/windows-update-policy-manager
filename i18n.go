package main

import "sync"

type uiLanguage int

const (
	languageEnglish uiLanguage = iota
	languageJapanese

	primaryLanguageMask     = 0x03ff
	primaryLanguageJapanese = 0x11
)

var (
	languageOnce     sync.Once
	detectedLanguage uiLanguage
)

func currentLanguage() uiLanguage {
	languageOnce.Do(func() {
		detectedLanguage = languageEnglish
		if int(getUserDefaultUILanguage())&primaryLanguageMask == primaryLanguageJapanese {
			detectedLanguage = languageJapanese
		}
	})
	return detectedLanguage
}

func t(ja string, en string) string {
	if currentLanguage() == languageJapanese {
		return ja
	}
	return en
}
