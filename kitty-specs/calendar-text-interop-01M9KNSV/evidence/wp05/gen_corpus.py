"""Writes corpus-content-lines.json and overrides.json for the 12 comparator.

Every expected value below is written by hand from RFC 5545, the spec's
scenarios and the plan; same_as names a control row whose v1.11.1 output is
the expected result of an equivalent form.
"""
import json
import sys

out_dir = sys.argv[1]
cases, overrides = [], []
SRC = "calendar-text-interop"


def case(id, rule, set=False, limit=None, **kw):
    c = {"id": id, "source": SRC, "rule": rule}
    if set:
        c["set"] = True
    if limit:
        c["limit"] = limit
    c.update(kw)
    cases.append(c)


def ov(id, reason, **kw):
    o = {"id": id, "reason": reason}
    o.update(kw)
    overrides.append(o)


def lines(*ls, sep="\n"):
    return sep.join(ls)


# --- Controls: unchanged in both modes -------------------------------------
CTRL = ("DTSTART:20260101T090000Z", "RRULE:FREQ=DAILY;COUNT=3", "EXDATE:20260102T090000Z")
case("cl-control-set", lines(*CTRL), set=True)
CTZ = ("DTSTART;TZID=America/New_York:20260101T090000", "RRULE:FREQ=DAILY;COUNT=3",
       "EXDATE;TZID=America/New_York:20260102T090000")
case("cl-control-tzid-set", lines(*CTZ), set=True)
case("cl-control-rule", "FREQ=DAILY;COUNT=3")
case("cl-control-rule2", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=3")
case("cl-control-datetime-byhour", "DTSTART:20260101T000000Z\nRRULE:FREQ=DAILY;COUNT=2;BYHOUR=9")
case("cl-control-value-datetime", "DTSTART;VALUE=DATE-TIME:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2", set=True)
case("cl-control-date-exdate-tzid",
     "DTSTART;TZID=America/New_York:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE;TZID=America/New_York:20260102",
     set=True)
case("cl-e2-dtstart", "DTSTART;VALUE=PERIOD:20260101T090000Z\nRRULE:FREQ=DAILY", set=True)
ov("cl-e2-dtstart", "data model E-2: a VALUE other than DATE or DATE-TIME names its property and the value as written (rejected before with other text)",
   expected_error="DTSTART: unsupported VALUE=PERIOD")
case("cl-e2-rdate", "DTSTART:20260101T090000Z\nRDATE;VALUE=PERIOD:20260105T090000Z/20260105T100000Z", set=True)
ov("cl-e2-rdate", "data model E-2: a VALUE other than DATE or DATE-TIME names its property and the value as written (rejected before with other text)",
   expected_error="RDATE: unsupported VALUE=PERIOD")
case("cl-e2-exdate", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nEXDATE;VALUE=period:20260102T090000Z", set=True)
ov("cl-e2-exdate", "data model E-2: a VALUE other than DATE or DATE-TIME names its property and the value as written (rejected before with other text)",
   expected_error="EXDATE: unsupported VALUE=period")
case("cl-control-bysecond-61", "DTSTART:20260101T000000Z\nRRULE:FREQ=MINUTELY;COUNT=2;BYSECOND=61")
case("cl-control-unknown-part", "DTSTART:20260101T000000Z\nRRULE:FREQ=DAILY;FOO=1", set=True)

# --- Content-line forms of the control set (FR-001..FR-006) ----------------
same = "same as cl-control-set: %s (RFC 5545 %s; %s)"
forms = {
    "cl-crlf-set": (lines(*CTRL, sep="\r\n"), "CRLF line endings", "3.1", "FR-001"),
    "cl-cr-set": (lines(*CTRL, sep="\r"), "bare CR line endings", "3.1", "FR-001"),
    "cl-fold-crlf-set": ("DTSTART:20260101T090000Z\r\nRRULE:FREQ=DAILY;\r\n COUNT=3\r\nEXDATE:20260102T09\r\n\t0000Z",
                         "CRLF folds, space and tab", "3.1", "FR-002"),
    "cl-fold-lf-set": ("DTSTART:2026010\n 1T090000Z\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE:20260102T090000Z",
                       "an LF fold inside a value", "3.1", "FR-002, D24 (a)"),
    "cl-fold-cr-set": ("DTSTART:20260101T090000Z\rRRULE:FREQ=DA\r ILY;COUNT=3\rEXDATE:20260102T090000Z",
                       "a bare-CR fold", "3.1", "FR-002, D24 (a)"),
    "cl-lower-set": ("dtstart:20260101t090000z\nrrule:freq=daily;count=3\nexdate:20260102t090000z",
                     "lower-case names and values", "2, 3.1", "FR-003, FR-004"),
    "cl-lower-values-set": ("DTSTART:20260101T090000Z\nRRULE:FREQ=daily;COUNT=3\nEXDATE:20260102T090000Z",
                            "a lower-case FREQ value", "3.1", "FR-004"),
    "cl-xparam-set": ('DTSTART;X-FOO=bar:20260101T090000Z\nRRULE;X-A=1:FREQ=DAILY;COUNT=3\nEXDATE;X-B="q;r:s";LANGUAGE=en:20260102T090000Z',
                      "unknown and X- parameters, one quoted with ';' and ':'", "3.2", "FR-005"),
}
for id, (rule, what, sec, fr) in forms.items():
    case(id, rule, set=True)
    ov(id, same % (what, sec, fr), same_as="cl-control-set")

case("cl-quoted-tzid-set", 'DTSTART;TZID="America/New_York":20260101T090000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;TZID="America/New_York":20260102T090000', set=True)
ov("cl-quoted-tzid-set", "same as cl-control-tzid-set: quoted TZID values (RFC 5545 3.2; FR-006)", same_as="cl-control-tzid-set")
case("cl-lower-tzid-param-set", "DTSTART;tzid=America/New_York:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;Tzid=America/New_York:20260102T090000", set=True)
ov("cl-lower-tzid-param-set", "same as cl-control-tzid-set: parameter names are case-insensitive (RFC 5545 2; FR-003)", same_as="cl-control-tzid-set")

# Rule-only entry points.
case("cl-lower-rule", "freq=daily;count=3")
ov("cl-lower-rule", "same as cl-control-rule: lower-case names and values (FR-003, FR-004)", same_as="cl-control-rule")
case("cl-param-rule", "RRULE;X-A=1:FREQ=DAILY;COUNT=3")
ov("cl-param-rule", "same as cl-control-rule: an RRULE content line with a parameter (FR-005)", same_as="cl-control-rule")
case("cl-crlf-rule", "DTSTART:20260101T090000Z\r\nRRULE:FREQ=DAILY;COUNT=3")
ov("cl-crlf-rule", "same as cl-control-rule2: CRLF in the two-line rule form (FR-001)", same_as="cl-control-rule2")
case("cl-fold-rule", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;\n COUNT=3")
ov("cl-fold-rule", "same as cl-control-rule2: a folded two-line rule (FR-002)", same_as="cl-control-rule2")
case("cl-lower-two-line-rule", "dtstart;x-y=z:20260101T090000Z\nrrule:FREQ=DAILY;count=3")
ov("cl-lower-two-line-rule", "same as cl-control-rule2: lower-case names, an X- parameter (FR-003, FR-005)", same_as="cl-control-rule2")

# --- Resolver rows (FR-007, FR-008) -----------------------------------------
NY3 = ["2026-01-01T14:00:00Z", "2026-01-03T14:00:00Z"]
case("cl-resolver-set", "DTSTART;TZID=Eastern Standard Time:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;TZID=Eastern Standard Time:20260102T090000", set=True)
ov("cl-resolver-set", "FR-007/FR-008: the resolver maps Eastern Standard Time to America/New_York; occurrences as cl-control-tzid-set; the TZID is written as read",
   same_as="cl-control-tzid-set",
   expected_string="DTSTART;TZID=Eastern Standard Time:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;TZID=Eastern Standard Time:20260102T090000")
case("cl-resolver-dtstart", "DTSTART;TZID=Eastern Standard Time:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3")
ov("cl-resolver-dtstart", "FR-007: two-line rule with a resolved TZID; 09:00 in New York is 14:00Z",
   expected_error="", expected_string="DTSTART;TZID=Eastern Standard Time:20260101T090000\nRRULE:FREQ=DAILY;COUNT=3",
   expected_occurrences=["2026-01-01T14:00:00Z", "2026-01-02T14:00:00Z", "2026-01-03T14:00:00Z"], expected_exhausted=True)
case("cl-resolver-special-set",
     'DTSTART;TZID="Custom:East":20260101T090000\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;TZID="Pacific;Test":20260110T090000\nEXDATE;TZID="Tokyo,Std":20260102T230000',
     set=True)
ov("cl-resolver-special-set",
   "FR-007/FR-008: names with ':', ';' and ',' are read quoted and written quoted. Custom:East is a fixed UTC-5 zone named CustomEast (09:00 = 14:00Z); "
   "the Tokyo EXDATE 2026-01-02 23:00+09 is 14:00Z and removes the second occurrence; the Los Angeles RDATE 09:00 PST is 17:00Z",
   expected_error="",
   expected_string='DTSTART;TZID="Custom:East":20260101T090000\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;TZID="Pacific;Test":20260110T090000\nEXDATE;TZID="Tokyo,Std":20260102T230000',
   expected_occurrences=["2026-01-01T14:00:00Z", "2026-01-10T17:00:00Z"], expected_exhausted=True)
case("cl-resolver-floating-set", 'DTSTART;TZID="Custom:East":20260101T090000\nRRULE:FREQ=DAILY;COUNT=2\nRDATE:20260110T090000', set=True)
ov("cl-resolver-floating-set",
   "FR-008/FR-011: a floating RDATE inherits the resolved DTSTART zone and is written with its TZID as read (WP03 review 1)",
   expected_error="",
   expected_string='DTSTART;TZID="Custom:East":20260101T090000\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;TZID="Custom:East":20260110T090000',
   expected_occurrences=["2026-01-01T14:00:00Z", "2026-01-02T14:00:00Z", "2026-01-10T14:00:00Z"], expected_exhausted=True)
case("cl-resolver-utc-value-set", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;TZID=Eastern Standard Time:20260110T090000Z\nEXDATE;TZID=Eastern Standard Time:20260102T090000Z", set=True)
ov("cl-resolver-utc-value-set",
   "FR-007/FR-011: a UTC value under a resolved TZID is the UTC instant and is written as UTC, so the reparse keeps it (WP03 review 1)",
   expected_error="",
   expected_string="DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nRDATE:20260110T090000Z\nEXDATE:20260102T090000Z",
   expected_occurrences=["2026-01-01T09:00:00Z", "2026-01-10T09:00:00Z"], expected_exhausted=True)
# A zone outside the table keeps v1.11.1's error (no resolver).
case("cl-unknown-zone-set", "DTSTART;TZID=Nowhere/Zone:20260101T090000\nRRULE:FREQ=DAILY;COUNT=2", set=True)

# --- DATE values (FR-009, FR-010, D25 (b)) ----------------------------------
case("cl-exdate-date-dated", "DTSTART;VALUE=DATE:20260101\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102", set=True)
ov("cl-exdate-date-dated", "FR-009, story 3 scenario 1: the DATE EXDATE is written as DATE",
   expected_string="DTSTART;VALUE=DATE:20260101\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102")
case("cl-rdate-date", "DTSTART;VALUE=DATE:20260101\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;VALUE=DATE:20260110", set=True)
ov("cl-rdate-date", "FR-009, story 3 scenario 2: the DATE RDATE is written as DATE",
   expected_string="DTSTART;VALUE=DATE:20260101\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;VALUE=DATE:20260110")
case("cl-exdate-date-timed", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102", set=True)
ov("cl-exdate-date-timed", "D25 (b): a DATE EXDATE removes the 09:00 occurrence on its date; written as DATE (FR-009)",
   expected_string="DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102",
   expected_occurrences=["2026-01-01T09:00:00Z", "2026-01-03T09:00:00Z"], expected_exhausted=True)
case("cl-exdate-date-ny", "DTSTART;TZID=America/New_York:20260101T200000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102", set=True)
ov("cl-exdate-date-ny", "D25 (b): the civil date in the occurrence's own zone decides; 2026-01-02 20:00 New York (01:00Z on the 3rd) is removed",
   expected_string="DTSTART;TZID=America/New_York:20260101T200000\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102",
   expected_occurrences=["2026-01-02T01:00:00Z", "2026-01-04T01:00:00Z"], expected_exhausted=True)
case("cl-exdate-date-hourly", "DTSTART:20260101T220000Z\nRRULE:FREQ=HOURLY;COUNT=30\nRDATE:20260102T153000Z\nEXDATE;VALUE=DATE:20260102", set=True, limit=40)
ov("cl-exdate-date-hourly", "D25 (b): every HOURLY occurrence and the RDATE on 2026-01-02 are removed; COUNT=30 counts 22:00 on the 1st to 03:00 on the 3rd",
   expected_string="DTSTART:20260101T220000Z\nRRULE:FREQ=HOURLY;COUNT=30\nRDATE:20260102T153000Z\nEXDATE;VALUE=DATE:20260102",
   expected_occurrences=["2026-01-01T22:00:00Z", "2026-01-01T23:00:00Z", "2026-01-03T00:00:00Z",
                         "2026-01-03T01:00:00Z", "2026-01-03T02:00:00Z", "2026-01-03T03:00:00Z"],
   expected_exhausted=True)
case("cl-exdate-date-duplicate", "DTSTART:20260102T010000Z\nRRULE:FREQ=DAILY;COUNT=1\nRDATE;TZID=America/New_York:20260101T200000\nEXDATE;VALUE=DATE:20260101", set=True)
ov("cl-exdate-date-duplicate",
   "D25 (b), FR-009: the RDATE (2026-01-01 20:00 New York) and the RRULE (2026-01-02 01:00Z) are one instant; the RRULE's civil date is allowed, so the instant stays whatever the order (WP03 review 1); the EXDATE is written as DATE",
   expected_string="DTSTART:20260102T010000Z\nRRULE:FREQ=DAILY;COUNT=1\nRDATE;TZID=America/New_York:20260101T200000\nEXDATE;VALUE=DATE:20260101")
case("cl-mixed-rdate", "DTSTART:20260101T090000Z\nRDATE:20260105,20260106T090000Z", set=True)
ov("cl-mixed-rdate", "FR-009, R-6 mixed lists: each value keeps its own form",
   expected_string="DTSTART:20260101T090000Z\nRDATE;VALUE=DATE:20260105\nRDATE:20260106T090000Z")
case("cl-denver", "DTSTART;TZID=America/Denver:20180101T090000\nRDATE:20180223\nRDATE;VALUE=DATE;TZID=America/Denver:20180224", set=True)
ov("cl-denver", "FR-009: a DATE value with no TZID is written as DATE; one with a TZID is written as before",
   expected_string="DTSTART;TZID=America/Denver:20180101T090000\nRDATE;VALUE=DATE:20180223\nRDATE;TZID=America/Denver:20180224T000000")

# --- DATE start with time parts (FR-012, FR-013) ----------------------------
D = "DTSTART;VALUE=DATE:20260101\nRRULE:"
datestart = {
    "daily": ("FREQ=DAILY;COUNT=2;BYHOUR=9", ["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"]),
    "weekly": ("FREQ=WEEKLY;COUNT=2;BYMINUTE=30", ["2026-01-01T00:00:00Z", "2026-01-08T00:00:00Z"]),
    "monthly": ("FREQ=MONTHLY;COUNT=2;BYSECOND=5", ["2026-01-01T00:00:00Z", "2026-02-01T00:00:00Z"]),
    "yearly": ("FREQ=YEARLY;COUNT=2;BYHOUR=9,10", ["2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z"]),
    "hourly": ("FREQ=HOURLY;COUNT=3;BYHOUR=9", ["2026-01-01T00:00:00Z", "2026-01-01T01:00:00Z", "2026-01-01T02:00:00Z"]),
    "minutely": ("FREQ=MINUTELY;COUNT=2;BYMINUTE=30", ["2026-01-01T00:00:00Z", "2026-01-01T00:01:00Z"]),
    "secondly": ("FREQ=SECONDLY;COUNT=2;BYSECOND=30", ["2026-01-01T00:00:00Z", "2026-01-01T00:00:01Z"]),
    "bysetpos": ("FREQ=DAILY;COUNT=2;BYSETPOS=1;BYHOUR=9", ["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"]),
    "bysecond60": ("FREQ=DAILY;COUNT=2;BYSECOND=60", ["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"]),
}
for name, (rule, occ) in datestart.items():
    reason = "FR-012/FR-013 (D17 (b), D19 (a)): with a DATE DTSTART the time parts are ignored; the rule evaluates as without them"
    if name == "bysecond60":
        reason += "; R-9: this step precedes the leap-second rule, so the dates remain"
        extra = {"expected_error": "", "expected_string": D + rule}
    else:
        extra = {}
    case("cl-datestart-" + name, D + rule)
    ov("cl-datestart-" + name, reason, expected_occurrences=occ, expected_exhausted=True, **extra)
case("cl-datestart-inline", "DTSTART=20260101;FREQ=DAILY;COUNT=2;BYHOUR=9")
ov("cl-datestart-inline", "FR-012/FR-013: an inline DATE DTSTART part also ignores the time parts",
   expected_occurrences=["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"], expected_exhausted=True)
case("cl-datestart-set", D + "FREQ=DAILY;COUNT=2;BYHOUR=9", set=True)
ov("cl-datestart-set", "FR-012/FR-013: a set's DATE DTSTART also ignores the time parts",
   expected_occurrences=["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"], expected_exhausted=True)

# --- Leap second (FR-014, D18 (a)) ------------------------------------------
B = "DTSTART:20260101T000000Z\nRRULE:"
for freq in ["YEARLY", "MONTHLY", "WEEKLY", "DAILY", "HOURLY", "MINUTELY", "SECONDLY"]:
    for end_name, end in [("count", ";COUNT=2"), ("until", ";UNTIL=20270101T000000Z"), ("open", "")]:
        rule = "FREQ=" + freq + end + ";BYSECOND=60"
        id = "cl-leap-%s-%s" % (freq.lower(), end_name)
        case(id, B + rule)
        ov(id, "FR-014 (D18 (a)): BYSECOND=60 is accepted and never occurs; the rule ends with no occurrences",
           expected_error="", expected_string=B + rule, expected_occurrences=[], expected_exhausted=True)
case("cl-leap-0-60", B + "FREQ=MINUTELY;COUNT=2;BYSECOND=0,60")
ov("cl-leap-0-60", "FR-014, story 4 scenario 3: BYSECOND=0,60 gives the occurrences of BYSECOND=0",
   expected_error="", expected_string=B + "FREQ=MINUTELY;COUNT=2;BYSECOND=0,60",
   expected_occurrences=["2026-01-01T00:00:00Z", "2026-01-01T00:01:00Z"], expected_exhausted=True)

# --- D24 (a): an indented line after an ignored line joins it ---------------
case("cl-d24-indented", "DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nX-UNKNOWN:foo\n RDATE:20260110T090000Z", set=True)
ov("cl-d24-indented", "D24 (a): the indented RDATE is a fold of the ignored X-UNKNOWN line, so the set has no RDATE",
   expected_error="", expected_string="DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2",
   expected_occurrences=["2026-01-01T09:00:00Z", "2026-01-02T09:00:00Z"], expected_exhausted=True)

# --- E-6: an unterminated quoted value --------------------------------------
case("cl-e6-dtstart", 'DTSTART;TZID="America/New_York:20260101T090000\nRRULE:FREQ=DAILY', set=True)
ov("cl-e6-dtstart", "data model E-6: an unterminated quoted value names its property",
   expected_error="DTSTART: unterminated quoted parameter value")
case("cl-e6-rdate", 'DTSTART:20260101T090000Z\nRDATE;X-A="a:20260105T090000Z', set=True)
ov("cl-e6-rdate", "data model E-6: an unterminated quoted value names its property",
   expected_error="RDATE: unterminated quoted parameter value")

# --- Rows of earlier corpora whose result changes on purpose ---------------
ov("option-007", "corpus-dst. FR-014 (D18 (a)): NewRRule accepts BYSECOND=60; the YEARLY rule has no occurrences and ends at once",
   expected_error="", expected_string="DTSTART:20260105T100000Z\nRRULE:FREQ=YEARLY;BYSECOND=60",
   expected_occurrences=[], expected_exhausted=True)
ov("set-error-bysecond-60", "corpus-conformance. FR-014 (D18 (a)): the set's MINUTELY BYSECOND=60 rule is accepted and has no occurrences",
   expected_error="", expected_string="DTSTART:20270101T000000Z\nRRULE:FREQ=MINUTELY;BYSECOND=60",
   expected_occurrences=[], expected_exhausted=True)
ov("existing-error-02", "corpus-conformance. FR-003/FR-004: lower-case 'freq=daily' is FREQ=DAILY; no COUNT, so the first 16 days from 2027-01-01",
   expected_error="", expected_string="DTSTART:20270101T000000Z\nRRULE:FREQ=DAILY",
   expected_occurrences=["2027-01-%02dT00:00:00Z" % d for d in range(1, 17)], expected_exhausted=False)
ov("datestart-byhour", "corpus-conformance. FR-012/FR-013: BYHOUR is ignored with a DATE DTSTART; the dates at midnight",
   expected_occurrences=["2027-01-01T00:00:00Z", "2027-01-02T00:00:00Z"])
ov("datestart-byminute-bysecond", "corpus-conformance. FR-012/FR-013: BYMINUTE and BYSECOND are ignored with a DATE DTSTART; the dates at midnight",
   expected_occurrences=["2027-01-01T00:00:00Z", "2027-01-02T00:00:00Z", "2027-01-03T00:00:00Z"])
ov("datestart-byhour-set", "corpus-conformance. FR-012/FR-013: BYHOUR is ignored with a DATE DTSTART; WEEKLY COUNT=4 gives four Fridays at midnight",
   expected_occurrences=["2027-01-01T00:00:00Z", "2027-01-08T00:00:00Z", "2027-01-15T00:00:00Z", "2027-01-22T00:00:00Z"])

json.dump({"baseline": "v1.11.1",
           "provenance": {"note": "Content-line, resolver, DATE-value and RFC-rule rows for v1.12.0 (calendar-text interoperability). "
                                  "Expected results are in overrides.json, written by hand; same_as names an equivalent control row."},
           "cases": cases},
          open(out_dir + "/corpus-content-lines.json", "w"), indent=1, ensure_ascii=False)
open(out_dir + "/corpus-content-lines.json", "a").write("\n")
json.dump({"overrides": overrides}, open(out_dir + "/overrides.json", "w"), indent=1, ensure_ascii=False)
open(out_dir + "/overrides.json", "a").write("\n")
print(len(cases), "cases,", len(overrides), "overrides")
