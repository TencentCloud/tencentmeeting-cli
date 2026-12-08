package meeting

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"tmeet/internal"
	"tmeet/internal/core/thttp"
	restProxy "tmeet/internal/proxy/rest-proxy"
)

// fetchMeetingDetail performs a plain GET of one meeting by ID and returns the
// raw response data. It deliberately applies no field conversion and no
// enrichment (records / minutes): the caller decides how to render the result,
// so the read-back stays a single cheap HTTP call and never surprises the
// caller with extra fields or network round-trips.
func fetchMeetingDetail(ctx context.Context, tmeet *internal.Tmeet, meetingID string) (string, error) {
	pathParams := thttp.PathParams{}
	pathParams.Set("meetingId", meetingID)
	queryParams := thttp.QueryParams{}
	queryParams.Set("instanceid", "1") // PC, fixed value
	queryParams.Set("operator_id", tmeet.UserConfig.OpenId)
	queryParams.Set("operator_id_type", "2") // OpenId

	req := &thttp.Request{
		ApiURI:      "/v1/meetings/{meetingId}",
		QueryParams: queryParams,
		PathParams:  pathParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return "", err
	}
	return rsp.Data, nil
}

// extractMeetingIDFromCreate extracts the meeting_id from the `meeting create`
// write response. An empty result (parse error, or no meeting_info_list entry)
// signals "nothing to read back": readback.DoByKey then skips the GET and the
// create command prints its original response untouched.
func extractMeetingIDFromCreate(writeData string) string {
	var payload struct {
		MeetingInfoList []struct {
			MeetingID string `json:"meeting_id"`
		} `json:"meeting_info_list"`
	}
	if err := json.Unmarshal([]byte(writeData), &payload); err != nil {
		return ""
	}
	if len(payload.MeetingInfoList) == 0 {
		return ""
	}
	return payload.MeetingInfoList[0].MeetingID
}

// meetingReadBackReader builds the Reader used by readback.Do for commands
// whose read-back target is a single meeting detail. key is evaluated lazily
// (after the write succeeds) so callers can derive it from the write response.
// A trailer is appended to the read function so the returned error carries
// enough context to be diagnosable from the warn log.
func meetingReadBackReader(key func() string) func(context.Context, *internal.Tmeet) (string, error) {
	return func(ctx context.Context, tmeet *internal.Tmeet) (string, error) {
		meetingID := key()
		if meetingID == "" {
			return "", nil // empty key == nothing to read back
		}
		data, err := fetchMeetingDetail(ctx, tmeet, meetingID)
		if err != nil {
			return "", fmt.Errorf("fetch meeting %s: %w", meetingID, err)
		}
		return data, nil
	}
}
