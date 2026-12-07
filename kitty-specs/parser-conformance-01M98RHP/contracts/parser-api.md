# Contract: Parser API (exported additions, v1.11.0)

```go
// ErrNonConformingRule is wrapped by errors from the conformance checks
// that Parser{Lenient: true} skips: rule text that RFC 5545 section 3.3.10
// forbids and that earlier versions accepted. Errors earlier versions
// already returned keep their text and do not wrap it, and neither do the
// value-range errors that ROption and the StrToROption functions now report
// (they keep NewRRule's text). It reports the first
// such fault; other faults in the same text, such as a later invalid line in
// a set, can still make Parser{Lenient: true} fail. Test with errors.Is.
var ErrNonConformingRule = errors.New("rule does not conform to RFC 5545")

// Parser parses RFC 5545 rule text. The zero value rejects rule forms
// RFC 5545 forbids, as the StrTo… functions do. A Parser holds no state
// and is safe for concurrent use.
type Parser struct {
	// Lenient accepts every rule form that v1.10.0 accepted and evaluates
	// it exactly as v1.10.0 did, so stored rules can be loaded and migrated.
	Lenient bool
}

func (p Parser) ROption(rfcString string, loc *time.Location) (*ROption, error) // StrToROptionInLocation
func (p Parser) RRule(rfcString string) (*RRule, error)                        // StrToRRule
func (p Parser) RRuleSet(s string) (*Set, error)                               // StrToRRuleSet
func (p Parser) RRuleSetFromLines(ss []string, defaultLoc *time.Location) (*Set, error) // StrSliceToRRuleSetInLoc
```

Equivalences (all must hold, tested):

| Existing function | Equals |
|---|---|
| `StrToROption(s)` | `Parser{}.ROption(s, time.UTC)` |
| `StrToROptionInLocation(s, loc)` | `Parser{}.ROption(s, loc)` |
| `StrToRRule(s)` | `Parser{}.RRule(s)` |
| `StrToRRuleSet(s)` | `Parser{}.RRuleSet(s)` |
| `StrSliceToRRuleSet(ss)` | `Parser{}.RRuleSetFromLines(ss, time.UTC)` |
| `StrSliceToRRuleSetInLoc(ss, loc)` | `Parser{}.RRuleSetFromLines(ss, loc)` |

Existing signatures are unchanged. `NewRRule` and `ROption` are unchanged. Under the default,
`ROption` and the options-returning functions also apply the value-range validation `NewRRule`
applies (same messages, not wrapping `ErrNonConformingRule`), except that BYSECOND may be 60 as
RFC 5545 allows, so a successful default parse always conforms; the lenient parser does
not, as in v1.10.0.
