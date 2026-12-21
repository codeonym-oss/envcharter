package contract

// Finding codes are stable: people grep for them, and SPEC.md documents them.
// E- codes fail a run, W- codes are advice.
const (
	Missing   = "E-MISSING"
	NoFile    = "E-NOFILE"
	Unfilled  = "E-TOKEN"
	Empty     = "E-EMPTY"
	Length    = "E-LEN"
	Type      = "E-TYPE"
	OneOf     = "E-ONE-OF"
	Policy    = "E-POLICY"
	Same      = "E-SAME"
	Diff      = "E-DIFF"
	Fixed     = "E-FIXED"
	BadSpec   = "E-SPEC"
	Ref       = "E-REF"
	Layer     = "E-LAYER"
	Hazard    = "E-PARSE"
	Supply    = "W-SUPPLY"
	Orphan    = "W-ORPHAN"
	Drift     = "W-DRIFT"
	Duplicate = "W-DUPLICATE"
	Syntax    = "W-SYNTAX"
	UnknownTo = "W-REF"
)

// Codes maps every code to its one-line meaning.
var Codes = map[string]string{
	Missing:   "declared in the spec, absent from the env file",
	NoFile:    "the env file a spec describes does not exist",
	Unfilled:  "still holds a <CHANGE_ME> placeholder",
	Empty:     "empty, and not marked nullable",
	Length:    "wrong length",
	Type:      "wrong type",
	OneOf:     "not one of the allowed values",
	Policy:    "fails a named policy",
	Same:      "does not match the value it must equal",
	Diff:      "matches a value it must differ from",
	Fixed:     "changed from the spec's value, which is not a setting",
	BadSpec:   "the spec itself is malformed or contradicts itself",
	Ref:       "a reference names a key its spec does not declare",
	Layer:     "repeats its base file verbatim",
	Hazard:    "env file readers disagree about what this line means",
	Supply:    "still the placeholder, and only a person can supply it",
	Orphan:    "present in the env file, not declared in the spec",
	Drift:     "differs from the spec's default",
	Duplicate: "assigned more than once; the last one wins",
	Syntax:    "not a KEY=value line; ignored",
	UnknownTo: "a reference names a file no spec describes",
}

// Finding is one problem at one place. It never quotes a value: findings end up
// in CI logs and tickets. Line is 1-based (0 means the whole file); Start and
// End are byte offsets in that line.
type Finding struct {
	Code   string
	File   string
	Key    string
	Line   int
	Start  int
	End    int
	Detail string
}

func (f Finding) IsError() bool { return f.Code[0] == 'E' }

func (f Finding) Severity() string {
	if f.IsError() {
		return "error"
	}
	return "warning"
}
