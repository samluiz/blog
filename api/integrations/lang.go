package integrations

import (
	"regexp"
	"strings"
)

var ptWordRegex = regexp.MustCompile(`[a-zàáâãéêíóôõúç]+`)

var ptStopwords = map[string]struct{}{
	"para": {}, "como": {}, "com": {}, "uma": {}, "não": {}, "nao": {},
	"que": {}, "por": {}, "mais": {}, "seu": {}, "sua": {}, "seus": {},
	"suas": {}, "isso": {}, "este": {}, "esta": {}, "esse": {}, "essa": {},
	"sobre": {}, "quando": {}, "onde": {}, "porque": {}, "voce": {}, "você": {},
	"dos": {}, "das": {}, "nos": {}, "nas": {}, "pelo": {}, "pela": {},
	"como-fazer": {}, "usando": {}, "criando": {}, "entendendo": {}, "guia": {},
	"introdução": {}, "introducao": {}, "aplicação": {}, "aplicacao": {},
	"código": {}, "codigo": {}, "dados": {}, "banco": {}, "servidor": {},
}

// DetectLanguage returns "pt-BR" if the text looks Portuguese, otherwise "en".
func DetectLanguage(title, description string) string {
	text := strings.ToLower(title + " " + description)
	words := ptWordRegex.FindAllString(text, -1)
	if len(words) == 0 {
		return "en"
	}

	hits := 0
	for _, w := range words {
		if _, ok := ptStopwords[w]; ok {
			hits++
		}
	}

	// Count Portuguese diacritics as a strong signal too.
	if strings.ContainsAny(text, "ãõçêâáéíóú") && hits >= 1 {
		return "pt-BR"
	}
	if hits >= 2 {
		return "pt-BR"
	}
	return "en"
}
