package meeting

import (
	"net/http"
	"tmeet/internal"
	"tmeet/internal/cmdutil"
	middleWare "tmeet/internal/cmdutil/middleware"
	"tmeet/internal/core/thttp"
	"tmeet/internal/exception"
	"tmeet/internal/output"
	restProxy "tmeet/internal/proxy/rest-proxy"

	"github.com/spf13/cobra"
)

const (
	collectTypeByLink = 1 // collect by meeting link
	collectTypeByCode = 2 // collect by meeting code
)

// ListAddOptions holds the options for adding an existing meeting to the
// current user's meeting list (a.k.a. "collecting" a meeting on the
// server side). Only meeting-code / meeting-link lookup paths are
// supported.
type ListAddOptions struct {
	tmeet       *internal.Tmeet
	MeetingCode string // Meeting code, one of --meeting-code / --meeting-link
	MeetingLink string // Meeting link, one of --meeting-code / --meeting-link
	Password    string // Meeting password, required when the meeting is password-protected
}

// newListAddCmd adds an existing meeting to the current user's meeting
func newListAddCmd(tmeet *internal.Tmeet) *cobra.Command {
	opts := &ListAddOptions{tmeet: tmeet}
	cmd := &cobra.Command{
		Use:   "list-add",
		Short: "add an existing meeting to my meeting list",
		RunE: middleWare.Chain(
			opts.Run,
			middleWare.WithApiCmd(cmdutil.StaticApiCmd(cmdutil.ApiCmdMeetingListAdd)),
		),
	}

	// 填充参数
	cmd.Flags().StringVar(&opts.MeetingCode, "meeting-code", "", "meeting code")
	cmd.Flags().StringVar(&opts.MeetingLink, "meeting-link", "", "meeting link")
	cmd.Flags().StringVar(&opts.Password, "password", "", "meeting password, required when the meeting is password-protected")

	cmd.MarkFlagsOneRequired("meeting-code", "meeting-link")
	cmd.MarkFlagsMutuallyExclusive("meeting-code", "meeting-link")

	return cmd
}

func (o *ListAddOptions) Run(cmd *cobra.Command, args []string) error {
	params := map[string]interface{}{
		"operator_id":      o.tmeet.UserConfig.OpenId,
		"operator_id_type": 2, // OpenId
	}
	if o.Password != "" {
		params["password"] = o.Password
	}

	// Resolve the real meeting_id first (the server's collect-meeting
	// endpoint requires it as a path segment), then fill `collect_type`
	// and the matching lookup field in the body to keep both path and
	// body aligned with the server-side contract.
	var meetingID string
	switch {
	case o.MeetingLink != "":
		id, err := resolveMeetingIDByLink(cmd.Context(), o.tmeet, o.MeetingLink)
		if err != nil {
			return err
		}
		meetingID = id
		params["collect_type"] = collectTypeByLink
		params["meeting_url"] = o.MeetingLink
	case o.MeetingCode != "":
		id, err := resolveMeetingIDByCode(cmd.Context(), o.tmeet, o.MeetingCode)
		if err != nil {
			return err
		}
		meetingID = id
		params["collect_type"] = collectTypeByCode
		params["meeting_code"] = cmdutil.FormatMeetingCode(o.MeetingCode)
	default:
		return exception.InvalidArgsError.With("--meeting-code or --meeting-link is empty")
	}

	req := &thttp.Request{
		ApiURI: "/v1/collect-meeting/{meeting_id}",
		Body:   params,
		PathParams: thttp.PathParams{
			"meeting_id": meetingID,
		},
	}
	rsp, err := restProxy.RequestProxy(cmd.Context(), http.MethodPost, o.tmeet, req)
	if err != nil {
		return err
	}

	output.FormatPrint(cmd, rsp.Message, rsp.Data)
	return nil
}
