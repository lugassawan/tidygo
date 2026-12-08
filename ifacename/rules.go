package ifacename

import (
	"strings"
	"unicode"
)

// Only standard library and universal Go idioms belong in these tables; anything
// project-specific goes through Config.

// predicatePrefixes are first words that mark a method as a question, not a verb.
var predicatePrefixes = map[string]bool{"Is": true, "Has": true, "Can": true, "Should": true}

// nonVerbMethods are whole method names that are nouns.
var nonVerbMethods = map[string]bool{
	"Error": true, "ID": true, "Len": true, "Key": true, "Size": true, "Type": true, "Kind": true,
}

// knownNames maps a method to the established name of its interface.
var knownNames = map[string]string{"ServeHTTP": "Handler", "RoundTrip": "RoundTripper"}

// irregularNouns overrides the suggested spelling where the general rules read oddly.
var irregularNouns = map[string]string{
	"Visit": "Visitor", "Edit": "Editor", "Format": "Formatter", "Commit": "Committer",
}

// prepositions bind to the verb before them, so the two cannot be reordered.
var prepositions = map[string]bool{
	"At": true, "By": true, "For": true, "From": true, "In": true,
	"Into": true, "Of": true, "On": true, "To": true, "With": true,
}

// isNonVerb reports whether method has no sensible agent noun.
func isNonVerb(method string) bool {
	if nonVerbMethods[method] {
		return true
	}
	words := splitWords(method)
	return len(words) > 0 && predicatePrefixes[beforeDigit(words[0])]
}

// beforeDigit cuts word at its first digit, which also ends a predicate prefix (Is2FA).
func beforeDigit(word string) string {
	if i := strings.IndexFunc(word, unicode.IsDigit); i >= 0 {
		return word[:i]
	}
	return word
}
