package ifacename

import (
	"slices"
	"strings"
	"unicode"
)

func isAcceptedName(method, name string) bool {
	return slices.ContainsFunc(acceptedNames(method), func(candidate string) bool {
		return sameName(candidate, name)
	})
}

// acceptedNames derives every name accepted for method: its known name, agent
// nouns of the whole method name, and the forms built from any one of its words.
func acceptedNames(method string) []string {
	names := agentNouns(method)
	if known, ok := knownNames[method]; ok {
		names = append(names, known)
	}
	words := splitWords(method)
	for i, word := range words {
		if i > 0 && prepositions[word] {
			continue // a preposition past the first word is never the verb
		}
		for _, noun := range agentNouns(word) {
			names = append(names, wordForms(words, i, noun)...)
		}
	}
	return names
}

// wordForms places noun, the agent noun of words[i]: in place (GetterUser), after
// the other words (UserGetter) or alone (Getter). A verb followed by a preposition
// reads only in place (ReaderFrom).
func wordForms(words []string, i int, noun string) []string {
	before := strings.Join(words[:i], "")
	after := strings.Join(words[i+1:], "")
	inPlace := before + noun + after
	if i+1 < len(words) && prepositions[words[i+1]] {
		return []string{inPlace}
	}
	return []string{inPlace, before + after + noun, noun}
}

// sameName reports whether name spells candidate, ignoring the case of the first
// letter or, for an unexported name, of the whole leading word (jsonMarshaler).
func sameName(candidate, name string) bool {
	return upperFirst(candidate) == upperFirst(name) || name == lowerLeadingWord(candidate)
}

// suggest builds the example name for the diagnostic, cased to match whether the
// offending interface is exported.
func suggest(method string, exported bool) string {
	name := suggestedName(method)
	if exported {
		return upperFirst(name)
	}
	return lowerLeadingWord(name)
}

// suggestedName reads a multi-word method as verb then object (GetUser → UserGetter).
func suggestedName(method string) string {
	if known, ok := knownNames[method]; ok {
		return known
	}
	words := splitWords(method)
	if len(words) < 2 {
		return primaryNoun(method)
	}
	noun := primaryNoun(words[0])
	rest := strings.Join(words[1:], "")
	if prepositions[words[1]] {
		return noun + rest
	}
	return rest + noun
}

func agentNouns(word string) []string {
	r := []rune(word)
	n := len(r)
	if n == 0 {
		return nil
	}
	nouns := []string{word + "er", word + "or"}
	switch last := unicode.ToLower(r[n-1]); {
	case last == 'e':
		nouns = append(nouns, word+"r", string(r[:n-1])+"or")
	case last == 'y' && n > 1 && isConsonant(r[n-2]):
		nouns = append(nouns, string(r[:n-1])+"ier")
	case endsConsonantVowelConsonant(r):
		nouns = append(nouns, word+string(r[n-1])+"er")
	}
	return nouns
}

func primaryNoun(word string) string {
	if noun, ok := irregularNouns[word]; ok {
		return noun
	}
	r := []rune(word)
	n := len(r)
	if n == 0 {
		return word
	}
	switch last := unicode.ToLower(r[n-1]); {
	case isLatinateAte(word):
		return string(r[:n-1]) + "or"
	case last == 'e':
		return word + "r"
	case last == 'y' && n > 1 && isConsonant(r[n-2]):
		return string(r[:n-1]) + "ier"
	case endsConsonantVowelConsonant(r) && vowelGroups(r) == 1:
		return word + string(r[n-1]) + "er"
	default:
		return word + "er"
	}
}

// splitWords splits a camel-case name into words, keeping an acronym together
// (HTTPServe → HTTP, Serve).
func splitWords(name string) []string {
	r := []rune(name)
	if len(r) == 0 {
		return nil
	}
	var words []string
	start := 0
	for i := 1; i < len(r); i++ {
		if startsWord(r, i) {
			words = append(words, string(r[start:i]))
			start = i
		}
	}
	return append(words, string(r[start:]))
}

// startsWord reports whether a camel-case word begins at r[i], for i > 0.
func startsWord(r []rune, i int) bool {
	if !unicode.IsUpper(r[i]) {
		return false
	}
	prev := r[i-1]
	if unicode.IsLower(prev) || unicode.IsDigit(prev) {
		return true
	}
	// The last capital of an acronym starts the next word.
	if !unicode.IsUpper(prev) || i+1 >= len(r) || !unicode.IsLower(r[i+1]) {
		return false
	}
	return !endsPlural(r, i) && !inIPVersion(r, i)
}

// inIPVersion reports whether r[i] is the P of IPv4 or IPv6, which stay whole.
func inIPVersion(r []rune, i int) bool {
	rest := string(r[i-1:])
	return strings.HasPrefix(rest, "IPv4") || strings.HasPrefix(rest, "IPv6")
}

// endsPlural reports whether r[i] closes a plural acronym (IDs, URLs).
func endsPlural(r []rune, i int) bool {
	return r[i+1] == 's' && (i+2 == len(r) || unicode.IsUpper(r[i+2]))
}

// isLatinateAte reports whether word is a verb like Validate or Create whose
// agent noun takes -or (Validator, Creator) rather than -r. Update is the
// common exception (Updater).
func isLatinateAte(word string) bool {
	lower := strings.ToLower(word)
	return len(lower) > 4 && strings.HasSuffix(lower, "ate") && !strings.HasSuffix(lower, "pdate")
}

func isVowel(r rune) bool {
	switch unicode.ToLower(r) {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}

func isConsonant(r rune) bool {
	return unicode.IsLetter(r) && !isVowel(r)
}

// endsConsonantVowelConsonant reports whether r ends in a consonant-vowel-consonant
// triple whose final letter is not w, x or y (which do not double: Show → Shower).
func endsConsonantVowelConsonant(r []rune) bool {
	n := len(r)
	if n < 3 {
		return false
	}
	switch unicode.ToLower(r[n-1]) {
	case 'w', 'x', 'y':
		return false
	}
	return isConsonant(r[n-3]) && isVowel(r[n-2]) && isConsonant(r[n-1])
}

// vowelGroups counts runs of consecutive vowels, a rough syllable count.
func vowelGroups(r []rune) int {
	groups := 0
	inGroup := false
	for _, c := range r {
		if isVowel(c) {
			if !inGroup {
				groups++
			}
			inGroup = true
		} else {
			inGroup = false
		}
	}
	return groups
}

// lowerLeadingWord unexports name, lowering a leading acronym as a whole.
func lowerLeadingWord(name string) string {
	words := splitWords(name)
	if len(words) == 0 {
		return name
	}
	return strings.ToLower(words[0]) + name[len(words[0]):]
}

func upperFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
