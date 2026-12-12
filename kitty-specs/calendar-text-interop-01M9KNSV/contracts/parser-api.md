# Contract: parser API additions (v1.12.0)

Kent chose this shape as D22 (a) on 2026-12-11. Every existing exported identifier and signature
is unchanged.

```go
// TZIDResolver maps a TZID parameter value that time.LoadLocation cannot load
// to a location. ResolveTZID is called only after time.LoadLocation(name) fails,
// once for each TZID value read, possibly from several goroutines at once if the
// Parser is shared. The name is the TZID value as read, unquoted, in its
// original case.
type TZIDResolver interface {
	ResolveTZID(name string) (*time.Location, error)
}

// TZIDResolverFunc adapts a function to TZIDResolver.
type TZIDResolverFunc func(name string) (*time.Location, error)

// ResolveTZID calls f(name).
func (f TZIDResolverFunc) ResolveTZID(name string) (*time.Location, error)

// Adding Resolver stops unkeyed literals such as Parser{true} from compiling
// (decision D26 (a), accepted 2026-12-12); keyed literals such as Parser{Lenient: true} are unaffected.
type Parser struct {
	Lenient bool

	// Resolver, if set, maps TZID values that time.LoadLocation cannot load.
	// Values that load are never passed to it. Output writes the TZID as read,
	// so text printed from a resolved set parses back with the same resolver.
	// Comparing two Parsers whose Resolvers hold a non-comparable type (such as
	// a TZIDResolverFunc) panics, as for any interface comparison.
	Resolver TZIDResolver
}
```

## Behaviour

| Situation | Result |
|---|---|
| `time.LoadLocation(name)` succeeds | that location; the resolver is not called |
| it fails, and `Resolver` is nil | the error v1.11.1 returns, byte for byte |
| it fails, and the resolver returns `(loc, nil)` with loc non-nil | `loc` is used for evaluation; `TZID=<name as read>` is written back, quoted if it contains `;`, `:` or `,` |
| it fails, and the resolver returns an error | an error naming the TZID that includes both causes (data-model E-3) |
| it fails, and the resolver returns `(nil, nil)` | an error naming the TZID (data-model E-4) |

- The resolver applies to DTSTART, RDATE and EXDATE TZIDs read through the `Parser` methods.
- `StrTo*` functions and `Parser{}` use no resolver.
- `StrToDtStart`, `StrToDates` and `StrToDatesInLoc` keep their signatures. They gain the
  content-line tolerances but take no resolver.

## Content-line behaviour (all entry points, both modes)

| Input | Result |
|---|---|
| CRLF, LF and bare CR | each ends a line |
| a line break, then one space or tab | removed with that character (any of CRLF, LF or CR, in both modes: D24 (a)) |
| property, parameter and rule-part names | case-insensitive |
| values of FREQ, WKST, BYDAY weekdays, VALUE, and date-time letters | case-insensitive |
| TZID values and X- parameter values | kept as written |
| any parameter other than TZID and VALUE | ignored |
| a quoted parameter value | unquoted; `;`, `:` and `,` inside quotes do not split |
| VALUE other than DATE or DATE-TIME | error naming the value |
| TZID or VALUE repeated | as today: the last TZID wins, and each VALUE is checked |
