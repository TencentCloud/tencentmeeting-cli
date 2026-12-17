package meeting

import (
	"context"
	"encoding/json"
	"net/http"
	"tmeet/internal"
	"tmeet/internal/cmdutil"
	"tmeet/internal/core/thttp"
	"tmeet/internal/exception"
	restProxy "tmeet/internal/proxy/rest-proxy"
)

// meetingIDLookupRsp is the minimal response shape shared by both
// `GET /v1/meetings` (lookup by meeting code) and
// `GET /v1/meetings/query/meeting-by-short-url` (lookup by meeting
// link): we only care about the first entry's meeting_id.
type meetingIDLookupRsp struct {
	MeetingInfoList []struct {
		MeetingID string `json:"meeting_id"`
	} `json:"meeting_info_list"`
}

// resolveMeetingIDByCode queries meeting details by meeting code and
// returns the meeting_id of the first matched meeting.
//
// It is intentionally a package-private helper (not attached to any
// *Options receiver) so that every command under `cmd/meeting` can
// reuse it without pulling in cobra.Command specifics.
func resolveMeetingIDByCode(ctx context.Context, tmeet *internal.Tmeet, code string) (string, error) {
	queryParams := thttp.QueryParams{}
	queryParams.Set("userid", tmeet.UserConfig.OpenId)
	queryParams.Set("instanceid", "1") // PC, fixed value
	queryParams.Set("meeting_code", cmdutil.FormatMeetingCode(code))

	req := &thttp.Request{
		ApiURI:      "/v1/meetings",
		QueryParams: queryParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return "", err
	}

	var parsed meetingIDLookupRsp
	if err := json.Unmarshal([]byte(rsp.Data), &parsed); err != nil {
		return "", exception.InvalidArgsError.With("failed to parse meeting info from meeting-code response")
	}
	if len(parsed.MeetingInfoList) == 0 {
		return "", exception.InvalidArgsError.With("no meeting found for meeting-code: " + code)
	}
	return parsed.MeetingInfoList[0].MeetingID, nil
}

// resolveMeetingIDByLink queries meeting details by meeting link (short
// URL) and returns the meeting_id of the first matched meeting.
func resolveMeetingIDByLink(ctx context.Context, tmeet *internal.Tmeet, link string) (string, error) {
	queryParams := thttp.QueryParams{}
	queryParams.Set("meeting_short_url", link)
	queryParams.Set("userid", tmeet.UserConfig.OpenId)
	queryParams.Set("instanceid", "1") // PC, fixed value
	queryParams.Set("operator_id", tmeet.UserConfig.OpenId)
	queryParams.Set("operator_id_type", "2") // OpenId

	req := &thttp.Request{
		ApiURI:      "/v1/meetings/query/meeting-by-short-url",
		QueryParams: queryParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return "", err
	}

	var parsed meetingIDLookupRsp
	if err := json.Unmarshal([]byte(rsp.Data), &parsed); err != nil {
		return "", exception.InvalidArgsError.With("failed to parse meeting info from meeting-link response")
	}
	if len(parsed.MeetingInfoList) == 0 {
		return "", exception.InvalidArgsError.With("no meeting found for meeting-link: " + link)
	}
	return parsed.MeetingInfoList[0].MeetingID, nil
}
