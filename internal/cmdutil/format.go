package cmdutil

import "github.com/spf13/pflag"

// Supported values for the global --format flag.
const (
	FormatJSON       = "json"
	FormatJSONPretty = "json-pretty"
)

// FormatFlagValues is the complete allow-list for --format. Register the flag
// via FormatVar; read the resolved value via output.GetFormat.
var FormatFlagValues = []string{FormatJSON, FormatJSONPretty}

// FormatVar registers the global --format flag on fs, bound to *target.
//
// The caller supplies the target because the flag lives on the root command
// and must outlive Execute; cmd/root.go owns that process-level variable.
// Values outside FormatFlagValues are rejected at flag-parsing time by
// EnumValue.Set instead of being silently ignored downstream.
func FormatVar(fs *pflag.FlagSet, target *string) {
	EnumVar(fs, target, "format", FormatJSON, FormatFlagValues,
		"output format: json(compact)|json-pretty(indented)")
}
