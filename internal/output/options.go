package output

import (
	"encoding/json"
	"strings"
	"tmeet/internal/utils"

	"github.com/spf13/cobra"
)

// optionsMsg defines the message.
type optionsMsg struct {
	cmd *cobra.Command

	data    string   // output data
	message string   // output message
	hints   []string // output hints

	// dropTraceId asks FormatPrint to omit trace_id from the envelope.
	// Only --compact sets it, preserving the historical behaviour where a
	// compact response carried neither trace_id nor message.
	dropTraceId bool

	// skipUpdateNotice, when true, tells FormatPrint not to append the
	// `_notice.update` block. Used by `tmeet update get` and related
	// commands whose primary payload IS the update notice content; the
	// outer wrapper would otherwise be redundant.
	skipUpdateNotice bool
}

// Option defines the options.
type Option func(msg *optionsMsg)

// getOptions gets the options.
func getOptions(msg *optionsMsg, opts ...Option) {
	for _, o := range opts {
		o(msg)
	}
}

// WithCompact defines the compact format. When --compact is on, only the
// fields listed in compactFields are kept; traceId and message are dropped.
// When --compact is off this option is a no-op.
//
// compactFields is used as-is: callers that need to append client-side
// enrichment field names (e.g. an injected "records" subtree that the remote
// schema whitelist does not know about) must merge them into the slice
// beforehand rather than relying on this option to do it.
func WithCompact(compactFields []string) Option {
	return func(msg *optionsMsg) {
		compact, _ := msg.cmd.Root().PersistentFlags().GetBool("compact")
		if !compact {
			return
		}

		// compact only keep the specified fields
		// traceId and message are not needed
		msg.dropTraceId = true
		msg.message = ""

		msg.data = string(utils.KeepFields([]byte(msg.data), 10, compactFields))
	}
}

// WithConvert defines the convert format.
func WithConvert(convertFields map[string]utils.FieldConverter) Option {
	return func(msg *optionsMsg) {
		msg.data = string(utils.ConvertFields([]byte(msg.data), 10, convertFields))
	}
}

// WithRewrite defines the rewrite format.
func WithRewrite(rules map[string]utils.ObjectRewriter) Option {
	return func(msg *optionsMsg) {
		if len(rules) == 0 {
			return
		}
		msg.data = string(utils.RewriteFields([]byte(msg.data), 10, rules))
	}
}

// WithContactSearchLogic defines the contact search logic.
func WithContactSearchLogic() Option {
	return func(msg *optionsMsg) {
		dataMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(msg.data), &dataMap)
		if err != nil {
			// do nothing
			return
		}
		if dataUsers, ok := dataMap["users"].([]interface{}); ok && len(dataUsers) == 1 {
			// if the users only one, we need to keep the field open_id only
			msg.data = string(utils.KeepFields([]byte(msg.data), 10, []string{"open_id"}))
		}
	}
}

// WithHints defines the hints format.
// fn is a lazy function that generates hints, called only when output is rendered.
func WithHints(fn func(string) []string) Option {
	return func(msg *optionsMsg) {
		if fn != nil {
			msg.hints = fn(msg.data)
		}
	}
}

// MetaKeyFilterField is the reserved meta key whose value is itself a
// comma-separated list of extra fields to strip from the response.
const MetaKeyFilterField = "filter_field"

// WithMetaFieldFilter strips the given meta key from the response so that it
// never leaks to the caller. As a special case, when metaKey is
// "filter_field", the value of that meta key is treated as a comma-separated
// list of additional fields (name or dot path) to strip as well; this lets the
// downstream API drive per-endpoint field stripping without exposing a CLI
// flag.
func WithMetaFieldFilter(metaKey string) Option {
	return func(msg *optionsMsg) {
		if metaKey == "" {
			return
		}

		var root map[string]interface{}
		if err := json.Unmarshal([]byte(msg.data), &root); err != nil {
			return
		}
		rawVal, hasMeta := root[metaKey]
		if !hasMeta {
			return
		}

		// Always strip the meta key itself.
		fields := []string{metaKey}

		// Special case: `filter_field`'s value lists additional fields to strip.
		if metaKey == MetaKeyFilterField {
			raw, _ := rawVal.(string)
			for _, item := range strings.Split(raw, ",") {
				if s := strings.TrimSpace(item); s != "" {
					fields = append(fields, s)
				}
			}
		}

		msg.data = string(utils.DeleteFields([]byte(msg.data), 10, fields))
	}
}

// WithFnFilterFunc defines the filter function.
func WithFnFilterFunc(fn func(string) []string) Option {
	return func(msg *optionsMsg) {
		if fn == nil {
			return
		}
		deleteFields := fn(msg.data)

		msg.data = string(utils.DeleteFields([]byte(msg.data), 10, deleteFields))
	}
}

// WithTotalCountLogic defines the total count logic.
func WithTotalCountLogic() Option {
	return func(msg *optionsMsg) {
		dataMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(msg.data), &dataMap)
		if err != nil {
			// do nothing
			return
		}
		if totalCount, ok := dataMap["total_count"].(float64); ok && totalCount == 0 {
			// if total_count is 0, not show this field
			msg.data = string(utils.DeleteFields([]byte(msg.data), 10, []string{"total_count"}))
		}
	}
}

// WithoutUpdateNotice suppresses the automatic `_notice.update` injection
// performed by FormatPrint. It is intended for commands whose payload is
// already the update notice itself (notably `tmeet update get`), where
// wrapping the same information in a redundant _notice block would just
// clutter the output and confuse Agent-side rendering.
func WithoutUpdateNotice() Option {
	return func(msg *optionsMsg) {
		msg.skipUpdateNotice = true
	}
}
