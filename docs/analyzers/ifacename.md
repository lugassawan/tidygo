# ifacename

Requires a single-method interface to be named after its method plus an agent-noun suffix, the way the standard library does (`Read` → `Reader`, `Close` → `Closer`). The check is purely syntactic and works in tiers:

1. A method that is not a verb is [skipped](#skipped-methods).
2. A few methods also accept a [built-in name](#built-in-names).
3. Every other method must be named by its agent noun.
4. Whatever cannot be derived goes in [`allowed-names` or `ignored-methods`](#options).

An interface is checked when its body is exactly one exported method. Interfaces that embed another interface, contain a type-set element (`~int | ~string`), declare more than one method, or have an unexported sole method (the sealed-interface pattern, such as `type Node interface{ isNode() }` or `type Option interface{ apply(*cfg) }`) are skipped. Local (function-scope) and generic interfaces are checked too.

Accepted spellings are compared ignoring the case of the first letter, and an unexported name may lower a whole leading acronym (`jsonMarshaler`). For a word `w`:

| Rule | Example |
|---|---|
| `w` + `er` | `Read` → `Reader`, `String` → `Stringer`, `Marshal` → `Marshaler` |
| `w` ending in `e`: `w` + `r`, or drop the `e` and add `or` | `Close` → `Closer`, `Validate` → `Validator`, `Execute` → `Executor` |
| `w` + `or` | `Visit` → `Visitor`, `Edit` → `Editor` |
| consonant + `y`: replace `y` with `ier` | `Copy` → `Copier`, `Notify` → `Notifier` |
| consonant-vowel-consonant ending (not `w`, `x`, `y`): double the last letter | `Stop` → `Stopper`, `Run` → `Runner`, `Get` → `Getter` |

```go
// Bad
type FileRead interface{ Read() }          // reported, suggests Reader
type AccountGetter interface{ GetUser() }  // reported, suggests UserGetter
type Transport interface{ RoundTrip() }    // reported, suggests RoundTripper
type closeable interface{ Close() }        // reported, suggests closer

// Good
type Reader interface{ Read() }
type ReaderFrom interface{ ReadFrom() }
type UserGetter interface{ GetUser() }
type Marshaler interface{ MarshalJSON() ([]byte, error) }
type Handler interface{ ServeHTTP() }
type Fault interface{ Error() string }     // skipped: not a verb
```

The diagnostic's suggested name is an example, not the only accepted spelling. A built-in name is suggested first. Otherwise the first word takes the suffix and moves behind the rest (`GetUser` → `UserGetter`), staying in place before a preposition (`ReadFrom` → `ReaderFrom`). The suggestion is always itself an accepted name, but it assumes the method starts with its verb, so other shapes can read awkwardly (`OnClose` suggests `CloseOner`, although `Closer` passes).

## Multi-word methods

The spelling rules apply to the whole method name (`RoundTrip` → `RoundTripper`) or to any one of its camel-case words. That word's agent noun may be placed three ways:

| Placement | `GetUser` | `ReadByte` | `MarshalJSON` |
|---|---|---|---|
| In place | `GetterUser` | `ReaderByte` | `MarshalerJSON` |
| After the other words | `UserGetter` | `ByteReader` | `JSONMarshaler` |
| Alone | `Getter` | `Reader` | `Marshaler` |

The other words are kept all together or dropped all together: `GetUserByID` accepts `UserByIDGetter` and `Getter`, but not `UserGetter`. Words that are not in the method are never accepted (`FileReader` for `Read`).

A word followed by a preposition (`At`, `By`, `For`, `From`, `In`, `Into`, `Of`, `On`, `To`, `With`) is accepted in place only, so `ReadFrom` takes `ReaderFrom` and neither `FromReader` nor `Reader`. A preposition after the first word never takes the suffix itself (`Fromer`).

A plural acronym is one word (`GetIDs` accepts `IDsGetter` and `idsGetter`), and so are `IPv4` and `IPv6` (`ipv6AddressGetter`).

## Skipped methods

An interface is not checked, whatever its name, when its method:

- starts with the word `Is`, `Has`, `Can` or `Should` (`IsEvent`, `HasNext`, `Is2FAEnabled`). Only whole words count (a digit ends one), so `Issue`, `Cancel` and `Hash` are checked.
- is exactly `Error`, `ID`, `Len`, `Key`, `Size`, `Type` or `Kind`.
- is listed in `ignored-methods`.

## Built-in names

| Method | Name |
|---|---|
| `ServeHTTP` | `Handler` |
| `RoundTrip` | `RoundTripper` |

These are accepted in addition to the derived spellings.

## Known limitations

- **Exported marker methods** without a predicate prefix are reported: `type Expr interface{ Expr() }` suggests `Exprer`. Use `ignored-methods`.
- **Noun-phrase getters** such as `UserID` or `CreatedAt` are treated as verbs. Use `ignored-methods`.
- **Partial names** are reported: `UserGetter` for `GetUserByID`.
- **The alone form is permissive**: `Reader` passes for `ReadByte`. Any word can supply it, so a name that describes a different action also passes, such as `Recorder` for `LoadRecord` or `Stringer` for `WriteString`.
- **An acronym followed by `As` or `Is`** reads as a plural (`GetIDAsString` → `IDAs`). Only unexported names are affected: `IDAsStringGetter` passes, but `idAsStringGetter` is reported with the suggestion `idasStringGetter`.
- **Type aliases** (`type X = interface{ Read() }`) are checked like any other declaration.

## Dependencies

Only interfaces declared in the packages being linted are inspected. Interfaces declared in dependencies or the standard library (`io.ReaderFrom`) are never reported, and neither is *using* them (embedding one, or taking one as a parameter), because that is a reference, not a declaration. The only exposure is your own code declaring a name that mirrors a standard library one. Most pass (`Reader`, `ReaderFrom`, `ByteReader`, `Handler`); one that is not derived from its method, such as `FS` for `Open`, needs `allowed-names`.

## Options

| Option | Default | Description |
|---|---|---|
| `allowed-names` | `[]` | Interface names exempt from the check, for names that cannot be derived from the method (e.g. `FS` for `Open`). Matched exactly. |
| `ignored-methods` | `[]` | Method names whose interfaces are skipped, for methods that are not verbs. Matched exactly. |

```yaml
linters:
  settings:
    custom:
      tidygo:
        type: "module"
        settings:
          ifacename:
            allowed-names:
              - FS
            ignored-methods:
              - Expr
              - UserID
```
