package cmdutil

import (
	"strings"
	"tmeet/internal/exception"

	"github.com/spf13/pflag"
)

// EnumValue is a custom cobra Flag Value for enum type.
// It implements the pflag.Value interface.
type EnumValue struct {
	Value   *string
	Allowed []string
}

// String returns the string representation of the enum value.
func (e *EnumValue) String() string {
	if e.Value == nil || *e.Value == "" {
		return ""
	}
	return *e.Value
}

// Set sets the enum value from a string, validating against the allowed values.
func (e *EnumValue) Set(value string) error {
	for _, allowed := range e.Allowed {
		if value == allowed {
			*e.Value = value
			return nil
		}
	}
	return exception.InvalidArgsError.With("invalid value %q, allowed values: %s", value, strings.Join(e.Allowed, ", "))
}

// Type returns the type string for the enum flag.
func (e *EnumValue) Type() string {
	return "enum"
}

// EnumVar registers an enum flag on fs whose value is written to *target.
//
// It mirrors pflag.FlagSet.StringVar's signature (target / name / defaultVal /
// usage) plus an allowed list, so call sites migrate by swapping the function
// name. defaultVal is written to *target eagerly, matching StringVar's
// behavior, which keeps Flag.DefValue (and therefore --help) showing the real
// default instead of an empty string. Writing it eagerly does not count as a
// "set": a value passed on the command line still overrides it.
//
// defaultVal must be one of allowed so that a mis-wired call fails at
// registration time rather than producing a flag whose default the validator
// would reject.
func EnumVar(fs *pflag.FlagSet, target *string, name, defaultVal string, allowed []string, usage string) {
	*target = defaultVal
	fs.Var(&EnumValue{Value: target, Allowed: allowed}, name, usage)
}

// ensure EnumValue implements pflag.Value at compile time
var _ pflag.Value = &EnumValue{}
