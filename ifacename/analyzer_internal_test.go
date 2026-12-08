package ifacename

import (
	"slices"
	"testing"
)

const (
	read = "Read"
	// readLower is a defensive input: checkSpec skips unexported methods, so the
	// helpers never see one in practice, but they stay first-letter-case insensitive.
	readLower   = "read"
	readFrom    = "ReadFrom"
	serveHTTP   = "ServeHTTP"
	closeM      = "Close"
	copyM       = "Copy"
	stopM       = "Stop"
	visitM      = "Visit"
	validateM   = "Validate"
	formatM     = "Format"
	commitM     = "Commit"
	editM       = "Edit"
	getUser     = "GetUser"
	getUserByID = "GetUserByID"
	readByte    = "ReadByte"
	marshalJSON = "MarshalJSON"
	roundTrip   = "RoundTrip"
	stringM     = "String"
	writeTo     = "WriteTo"
	httpWord    = "HTTP"
	getIDs      = "GetIDs"
	writeString = "WriteString"
	getWord     = "Get"
	getIPv6     = "GetIPv6Address"

	reader         = "Reader"
	closer         = "Closer"
	copier         = "Copier"
	stopper        = "Stopper"
	visitor        = "Visitor"
	validator      = "Validator"
	readerFrom     = "ReaderFrom"
	formatter      = "Formatter"
	committer      = "Committer"
	editor         = "Editor"
	getter         = "Getter"
	userGetter     = "UserGetter"
	userByIDGetter = "UserByIDGetter"
	byteReader     = "ByteReader"
	jsonMarshaler  = "JSONMarshaler"
	roundTripper   = "RoundTripper"
	idsGetter      = "idsGetter"
	stringer       = "Stringer"
)

func TestSplitWords(t *testing.T) {
	cases := []struct {
		name string
		want []string
	}{
		{name: read, want: []string{read}},
		{name: readFrom, want: []string{read, "From"}},
		{name: serveHTTP, want: []string{"Serve", httpWord}},
		{name: "HTTPServe", want: []string{httpWord, "Serve"}},
		{name: "GetHTTPClient", want: []string{getWord, httpWord, "Client"}},
		{name: marshalJSON, want: []string{"Marshal", "JSON"}},
		{name: "Base64Encode", want: []string{"Base64", "Encode"}},
		{name: "ID", want: []string{"ID"}},
		{name: getIDs, want: []string{getWord, "IDs"}},
		{name: getIPv6, want: []string{getWord, "IPv6", "Address"}},
		{name: "IPv4", want: []string{"IPv4"}},
		{name: "ListURLs", want: []string{"List", "URLs"}},
		{name: "IDsByUser", want: []string{"IDs", "By", "User"}},
		{name: "X", want: []string{"X"}},
		{name: readLower, want: []string{readLower}},
		{name: "", want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := splitWords(c.name); !slices.Equal(got, c.want) {
				t.Errorf("splitWords(%q) = %q, want %q", c.name, got, c.want)
			}
		})
	}
}

func TestIsNonVerb(t *testing.T) {
	skipped := []string{
		"IsEvent", "HasNext", "CanRetry", "ShouldSkip", "Error", "ID", "Len", "Key", "Size", "Type", "Kind",
		// A digit ends the prefix word too.
		"Is2FAEnabled", "Has2FARecoveryCodes", "Is2faEnabled",
	}
	for _, method := range skipped {
		if !isNonVerb(method) {
			t.Errorf("isNonVerb(%q) = false, want true", method)
		}
	}
	// A predicate prefix must be a whole word, and a non-verb word must be the whole method.
	checked := []string{"Issue", "Cancel", "Hash", stringM, "Value", "Name", "TypeCheck", ""}
	for _, method := range checked {
		if isNonVerb(method) {
			t.Errorf("isNonVerb(%q) = true, want false", method)
		}
	}
}

// TestTablesAreAccepted pins that every built-in spelling passes the check it feeds.
func TestTablesAreAccepted(t *testing.T) {
	for word, noun := range irregularNouns {
		if got := agentNouns(word); !slices.Contains(got, noun) {
			t.Errorf("agentNouns(%q) = %v, missing irregular noun %q", word, got, noun)
		}
	}
	for method, name := range knownNames {
		if got := acceptedNames(method); !slices.Contains(got, name) {
			t.Errorf("acceptedNames(%q) = %v, missing known name %q", method, got, name)
		}
	}
}

func TestAgentNouns(t *testing.T) {
	cases := []struct {
		word string
		want []string
	}{
		{word: read, want: []string{reader, "Reador"}},
		{word: closeM, want: []string{closer, "Closor"}},
		{word: validateM, want: []string{"Validater", validator}},
		{word: copyM, want: []string{copier}},
		{word: stopM, want: []string{stopper}},
		{word: visitM, want: []string{visitor, "Visitter"}},
		{word: "Run", want: []string{"Runner"}},
		{word: "Show", want: []string{"Shower"}},
		{word: "Play", want: []string{"Player"}},
		{word: "Fix", want: []string{"Fixer"}},
	}
	for _, c := range cases {
		t.Run(c.word, func(t *testing.T) {
			got := agentNouns(c.word)
			for _, w := range c.want {
				if !slices.Contains(got, w) {
					t.Errorf("agentNouns(%q) = %v, missing %q", c.word, got, w)
				}
			}
		})
	}

	t.Run("never accepts an unrelated name", func(t *testing.T) {
		if got := agentNouns(read); slices.Contains(got, "Handler") {
			t.Errorf("agentNouns(%q) = %v, unexpectedly contains Handler", read, got)
		}
	})
	t.Run("empty word yields nothing", func(t *testing.T) {
		if got := agentNouns(""); len(got) != 0 {
			t.Errorf("agentNouns(%q) = %v, want none", "", got)
		}
	})
}

func TestAgentNounsExcludesBadSpellings(t *testing.T) {
	excluded := map[string]string{
		"Seek": "Seekker", // vowel pair before the last letter does not double
		"Show": "Showwer", // a trailing w does not double
		"Fix":  "Fixxer",  // a trailing x does not double
		"Play": "Playier", // vowel + y keeps the y
	}
	for word, bad := range excluded {
		if got := agentNouns(word); slices.Contains(got, bad) {
			t.Errorf("agentNouns(%q) = %v, must not contain %q", word, got, bad)
		}
	}
}

func TestIsAcceptedName(t *testing.T) {
	cases := []struct {
		method string
		iface  string
		want   bool
	}{
		{method: read, iface: reader, want: true},
		{method: read, iface: "reader", want: true},
		{method: readLower, iface: reader, want: true},
		{method: closeM, iface: closer, want: true},
		{method: validateM, iface: validator, want: true},
		{method: copyM, iface: copier, want: true},
		{method: stopM, iface: stopper, want: true},
		{method: visitM, iface: visitor, want: true},
		{method: stringM, iface: stringer, want: true},
		{method: "Marshal", iface: "Marshaler", want: true},
		{method: readFrom, iface: readerFrom, want: true},
		{method: writeTo, iface: "WriterTo", want: true},
		{method: "ReadAt", iface: "ReaderAt", want: true},
		{method: read, iface: "FileRead", want: false},
		{method: serveHTTP, iface: "Handler", want: true},
		{method: serveHTTP, iface: "Server", want: true},
		{method: serveHTTP, iface: "HTTPServer", want: true},
		{method: serveHTTP, iface: "httpServer", want: true},
		{method: serveHTTP, iface: "Endpoint", want: false},
		{method: getUser, iface: userGetter, want: true},
		{method: getUser, iface: "GetterUser", want: true},
		{method: getUser, iface: getter, want: true},
		{method: getUser, iface: "userGetter", want: true},
		{method: getUser, iface: "AccountGetter", want: false},
		{method: getUser, iface: "UserFetcher", want: false},
		{method: getUserByID, iface: userByIDGetter, want: true},
		{method: getUserByID, iface: getter, want: true},
		{method: getUserByID, iface: userGetter, want: false},
		{method: readByte, iface: byteReader, want: true},
		{method: readByte, iface: "FileReader", want: false},
		{method: writeString, iface: "StringWriter", want: true},
		{method: marshalJSON, iface: "Marshaler", want: true},
		{method: marshalJSON, iface: jsonMarshaler, want: true},
		{method: marshalJSON, iface: "jsonMarshaler", want: true},
		{method: marshalJSON, iface: "Encoder", want: false},
		{method: roundTrip, iface: roundTripper, want: true},
		{method: roundTrip, iface: "Transport", want: false},
		{method: readFrom, iface: reader, want: false},
		{method: formatM, iface: formatter, want: true},
		{method: commitM, iface: committer, want: true},
		{method: editM, iface: editor, want: true},
		{method: stringM, iface: "Text", want: false},
		{method: read, iface: "FileReader", want: false},
		{method: getIDs, iface: idsGetter, want: true},
		{method: getIPv6, iface: "IPv6AddressGetter", want: true},
		{method: getIPv6, iface: "ipv6AddressGetter", want: true},
		// A preposition never supplies the agent noun.
		{method: readFrom, iface: "Fromer", want: false},
		{method: "FindByID", iface: "Byer", want: false},
		// Any other word may stand alone.
		{method: writeString, iface: stringer, want: true},
		{method: "OnClose", iface: closer, want: true},
		{method: closeM, iface: "closeable", want: false},
		{method: readFrom, iface: "FromReader", want: false},
	}
	for _, c := range cases {
		t.Run(c.method+"/"+c.iface, func(t *testing.T) {
			if got := isAcceptedName(c.method, c.iface); got != c.want {
				t.Errorf("isAcceptedName(%q, %q) = %v, want %v", c.method, c.iface, got, c.want)
			}
		})
	}
}

func TestSuggest(t *testing.T) {
	cases := []struct {
		method   string
		exported bool
		want     string
	}{
		{method: read, exported: true, want: reader},
		{method: closeM, exported: true, want: closer},
		{method: copyM, exported: true, want: copier},
		{method: stopM, exported: true, want: stopper},
		{method: "Open", exported: true, want: "Opener"},
		{method: validateM, exported: true, want: validator},
		{method: "Create", exported: true, want: "Creator"},
		{method: "Update", exported: true, want: "Updater"},
		{method: "Date", exported: true, want: "Dater"},
		{method: readFrom, exported: true, want: readerFrom},
		{method: serveHTTP, exported: true, want: "Handler"},
		{method: serveHTTP, exported: false, want: "handler"},
		{method: roundTrip, exported: true, want: roundTripper},
		{method: getUser, exported: true, want: userGetter},
		{method: getUser, exported: false, want: "userGetter"},
		{method: getUserByID, exported: true, want: userByIDGetter},
		{method: readByte, exported: true, want: byteReader},
		{method: writeString, exported: true, want: "StringWriter"},
		{method: marshalJSON, exported: true, want: jsonMarshaler},
		{method: marshalJSON, exported: false, want: "jsonMarshaler"},
		{method: writeTo, exported: true, want: "WriterTo"},
		{method: visitM, exported: true, want: visitor},
		{method: formatM, exported: true, want: formatter},
		{method: commitM, exported: true, want: committer},
		{method: editM, exported: true, want: editor},
		{method: stringM, exported: true, want: stringer},
		{method: getIDs, exported: false, want: idsGetter},
		{method: getIPv6, exported: true, want: "IPv6AddressGetter"},
		{method: getIPv6, exported: false, want: "ipv6AddressGetter"},
		{method: "ListURLs", exported: false, want: "urlsLister"},
		{method: closeM, exported: false, want: "closer"},
		{method: readLower, exported: true, want: reader},
		{method: readLower, exported: false, want: "reader"},
	}
	for _, c := range cases {
		t.Run(c.method, func(t *testing.T) {
			if got := suggest(c.method, c.exported); got != c.want {
				t.Errorf("suggest(%q, %v) = %q, want %q", c.method, c.exported, got, c.want)
			}
		})
	}
}

// TestSuggestionIsAccepted pins that following the diagnostic's hint always yields
// a name the analyzer accepts, so a user never loops between suggest and the check.
func TestSuggestionIsAccepted(t *testing.T) {
	verbs := []string{
		read, closeM, copyM, stopM, visitM, validateM, "Open", "Create", "Update",
		formatM, commitM, "Submit", "Begin", "Control", "Reset", "Audit",
		"Flush", "Execute", "Handle", "Notify", "Run", getWord,
		getUser, getUserByID, readByte, marshalJSON, serveHTTP, roundTrip, readFrom, writeTo, editM,
	}
	for _, verb := range verbs {
		for _, exported := range []bool{true, false} {
			if got := suggest(verb, exported); !isAcceptedName(verb, got) {
				t.Errorf("suggest(%q, %v) = %q, which isAcceptedName rejects", verb, exported, got)
			}
		}
	}
}
