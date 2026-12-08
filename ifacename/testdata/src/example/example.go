package example

import "io"

// Passing: the interface is an agent noun of its only method.

type Reader interface{ Read() }

type Closer interface{ Close() error }

type Writer interface{ Write() }

type Stopper interface{ Stop() }

type Runner interface{ Run() }

type Copier interface{ Copy() }

type Validator interface{ Validate() error }

type Visitor interface{ Visit() }

type Stringer interface{ String() string }

type Marshaler interface{ Marshal() ([]byte, error) }

// ReaderFrom uses the standard library's "first word + -er + rest" form.
type ReaderFrom interface{ ReadFrom() }

// The interface name's first-letter case is ignored.
type reader interface{ Read() }

type Getter[T any] interface{ Get() T }

// A multi-word method may put the agent noun after its object, as the standard library does.
type UserGetter interface{ GetUser() }

type ByteReader interface{ ReadByte() (byte, error) }

type JSONMarshaler interface{ MarshalJSON() ([]byte, error) }

// Handler is the built-in role name for ServeHTTP.
type Handler interface{ ServeHTTP() }

// Methods that are not verbs are skipped whatever the interface is called.
type EventMarker interface{ IsEvent() }

type MFAStatus interface{ Is2FAEnabled() bool }

type Fault interface{ Error() string }

type Entity interface{ ID() string }

func localPassing() {
	type flusher interface{ Flush() }
	// The agent noun alone is accepted too.
	type Marshaler interface{ MarshalJSON() ([]byte, error) }
}

// Skipped: not exactly one named method.

type Multi interface {
	Read()
	Write()
}

type Empty interface{}

type EmbeddedOnly interface{ Reader }

type EmbeddedAndMethod interface {
	Reader
	Extra()
}

type EmbedsStdlib interface{ io.ReaderFrom }

type Number interface{ ~int | ~string }

type ConstraintAndMethod interface {
	~int | ~string
	Describe()
}

type _ interface{ Anything() }

// Sealed and marker interfaces have an unexported sole method and are skipped.

type Node interface{ isNode() }

type Option interface{ apply() }

// Reported.

type FileRead interface{ Read() } // want `single-method interface FileRead should be named after its method Read \(e\.g\. Reader\)`

type closeable interface{ Close() } // want `single-method interface closeable should be named after its method Close \(e\.g\. closer\)`

// An object that is not in the method name does not match.
type AccountGetter interface{ GetUser() } // want `single-method interface AccountGetter should be named after its method GetUser \(e\.g\. UserGetter\)`

type Text interface{ String() string } // want `single-method interface Text should be named after its method String \(e\.g\. Stringer\)`

type Transport interface{ RoundTrip() } // want `single-method interface Transport should be named after its method RoundTrip \(e\.g\. RoundTripper\)`

type Aliased = interface{ Read() } // want `single-method interface Aliased should be named after its method Read \(e\.g\. Reader\)`

type Box[T any] interface{ Get() T } // want `single-method interface Box should be named after its method Get \(e\.g\. Getter\)`

func localReported() {
	// Words are never dropped partially.
	type UserGetter interface{ GetUserByID() } // want `single-method interface UserGetter should be named after its method GetUserByID \(e\.g\. UserByIDGetter\)`
	type badLocal interface{ Flush() }         // want `single-method interface badLocal should be named after its method Flush \(e\.g\. flusher\)`
}
