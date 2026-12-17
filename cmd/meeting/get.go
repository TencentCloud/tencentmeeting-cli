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
	"tmeet/internal/utils"

	"github.com/spf13/cobra"
)

// GetOptions holds the options for getting meeting details.
type GetOptions struct {
	tmeet        *internal.Tmeet
	MeetingID    string // Meeting ID, highest priority
	MeetingCode  string // Meeting code
	SubMeetingID string // optional, sub meeting ID of a recurring meeting instance
	MeetingLink  string // Meeting link
}

// newGetCmd gets meeting details.
func newGetCmd(tmeet *internal.Tmeet) *cobra.Command {
	opts := &GetOptions{tmeet: tmeet}
	cmd := &cobra.Command{
		Use:   "get",
		Short: "get meeting details",
		RunE: middleWare.Chain(
			opts.Run,
			middleWare.WithApiCmd(cmdutil.FlagSwitch(
				cmdutil.FlagCase{
					When:   cmdutil.WhenStringFlagSet("meeting-id"),
					ApiCmd: cmdutil.ApiCmdMeetingGetById,
				},
				cmdutil.FlagCase{
					When:   cmdutil.WhenStringFlagSet("meeting-code"),
					ApiCmd: cmdutil.ApiCmdMeetingGetByCode,
				},
				cmdutil.FlagCase{
					When:   cmdutil.WhenStringFlagSet("meeting-link"),
					ApiCmd: cmdutil.ApiCmdMeetingGetByShortUrl,
				},
			)),
		),
	}

	// 填充参数
	cmd.Flags().StringVar(&opts.MeetingID, "meeting-id", "", "meeting ID, highest priority among the three lookup flags")
	cmd.Flags().StringVar(&opts.MeetingCode, "meeting-code", "", "meeting code")
	cmd.Flags().StringVar(&opts.MeetingLink, "meeting-link", "", "meeting link")
	cmd.Flags().StringVar(&opts.SubMeetingID, "sub-meeting-id", "",
		"sub meeting ID of a recurring meeting instance, not supported with --meeting-link")

	cmd.MarkFlagsOneRequired("meeting-id", "meeting-code", "meeting-link")
	cmd.MarkFlagsMutuallyExclusive("meeting-link", "sub-meeting-id")

	return cmd
}

func (o *GetOptions) Run(cmd *cobra.Command, args []string) error {
	var apiURI string
	pathParams := thttp.PathParams{}
	queryParams := thttp.QueryParams{}
	if o.MeetingID != "" {
		apiURI = "/v1/meetings/{meetingId}"
		pathParams.Set("meetingId", o.MeetingID)
		queryParams.Set("instanceid", "1") // PC, fixed value
		queryParams.Set("operator_id", o.tmeet.UserConfig.OpenId)
		queryParams.Set("operator_id_type", "2") // OpenId
		if o.SubMeetingID != "" {
			queryParams.Set("sub_meeting_id", o.SubMeetingID)
		}
	} else if o.MeetingCode != "" {
		apiURI = "/v1/meetings"
		pathParams = nil
		queryParams.Set("userid", o.tmeet.UserConfig.OpenId)
		queryParams.Set("instanceid", "1") // PC, fixed value
		queryParams.Set("meeting_code", cmdutil.FormatMeetingCode(o.MeetingCode))
		if o.SubMeetingID != "" {
			queryParams.Set("sub_meeting_id", o.SubMeetingID)
		}
	} else if o.MeetingLink != "" {
		apiURI = "/v1/meetings/query/meeting-by-short-url"
		pathParams = nil
		queryParams.Set("meeting_short_url", o.MeetingLink)
		queryParams.Set("userid", o.tmeet.UserConfig.OpenId)
		queryParams.Set("instanceid", "1") // PC, fixed value
		queryParams.Set("operator_id", o.tmeet.UserConfig.OpenId)
		queryParams.Set("operator_id_type", "2") // OpenId
	} else {
		return exception.InvalidArgsError.With("--meeting-id, --meeting-code or --meeting-link is empty")
	}

	req := &thttp.Request{
		ApiURI:      apiURI,
		QueryParams: queryParams,
		PathParams:  pathParams,
	}
	rsp, err := restProxy.RequestProxy(cmd.Context(), http.MethodGet, o.tmeet, req)
	if err != nil {
		return err
	}

	hints := make([]string, 0)
	// Enrich meeting with its recording basic info.
	// Enrich each meeting with its Yuanbao minute summary.
	if subMeetingExists([]byte(rsp.Data), "meeting_info_list", o.SubMeetingID) {
		rsp.Data = string(enrichMeetingsWithRecordsForSubMeeting(cmd.Context(), o.tmeet, []byte(rsp.Data), "meeting_info_list", o.SubMeetingID))
		rsp.Data = string(enrichMeetingsWithMinutesForSubMeeting(cmd.Context(), o.tmeet, []byte(rsp.Data), "meeting_info_list", o.SubMeetingID))
	} else {
		if o.SubMeetingID != "" {
			hints = append(hints, "传入的 --sub-meeting-id 在该会议中不存在，已降级为查询整场会议信息（不带子会议过滤）")
		}
		rsp.Data = string(enrichMeetingWithFullRecords(cmd.Context(), o.tmeet, []byte(rsp.Data), "meeting_info_list"))
		rsp.Data = string(enrichMeetingsWithMinutes(cmd.Context(), o.tmeet, []byte(rsp.Data), "meeting_info_list", false))
	}

	output.FormatPrint(cmd, rsp.Message, rsp.Data,
		output.WithConvert(meetingDetailConvertMap()),
		output.WithHints(func(s string) []string {
			return hints
		}))
	return nil
}

// meetingDetailConvertMap returns the field-conversion table for a single
// meeting detail payload (the shape returned by `meeting get --meeting-id`
// and by the read-back performed after `meeting create/update`). Keeping the
// table in one place guarantees the read-back output is byte-for-byte
// consistent with what a direct `meeting get` would print.
//
// A fresh map is returned on every call so callers cannot mutate each
// other's copy.
func meetingDetailConvertMap() map[string]utils.FieldConverter {
	return map[string]utils.FieldConverter{
		"start_time":                        utils.TimestampConverter,
		"end_time":                          utils.TimestampConverter,
		"meeting_info_list.status":          utils.MeetingStatusConverter,
		"meeting_type":                      utils.MeetingTypeConverter,
		"recurring_type":                    utils.MeetingRecurringTypeConverter,
		"time_zone":                         utils.Base64DecodeConverter,
		"creator_nickname":                  utils.Base64DecodeConverter, // creator nickname (base64 -> plain text)
		"until_date":                        utils.TimestampConverter,
		"until_type":                        utils.MeetingRecurringUntilTypeConverter,
		"media_start_time":                  utils.TimestampConverter,       // recording start time
		"duration":                          utils.DurationSecondsConverter, // recording duration (seconds -> HH:MM:SS)
		"meeting_info_list.records.subject": utils.Base64DecodeConverter,    // recording subject (base64 -> plain text)
		"meeting_info_list.description.attachments.expire_time": utils.TimestampConverter,
		"meeting_info_list.description.attachments.upload_time": utils.TimestampConverter,
		"meeting_info_list.description.attachments.type":        utils.MeetingAttachmentTypeConverter,
	}
}
