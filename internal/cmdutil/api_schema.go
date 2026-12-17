package cmdutil

import (
	"context"
	"encoding/json"
	"net/http"

	"tmeet/internal"
	"tmeet/internal/core/thttp"
	"tmeet/internal/log"
	restProxy "tmeet/internal/proxy/rest-proxy"
)

// ApiCmd defines the api cmd.
const (
	// ApiCmdMeetingCancel apiCmd meeting_cancel
	ApiCmdMeetingCancel = "meeting_cancel"
	// ApiCmdMeetingCreate apiCmd meeting_create
	ApiCmdMeetingCreate = "meeting_create"
	// ApiCmdMeetingGetById apiCmd meeting_get_by_id
	ApiCmdMeetingGetById = "meeting_get_by_id"
	// ApiCmdMeetingGetByCode apiCmd meeting_get_by_code
	ApiCmdMeetingGetByCode = "meeting_get_by_code"
	// ApiCmdMeetingGetByShortUrl apiCmd meeting_get_by_short_url
	ApiCmdMeetingGetByShortUrl = "meeting_get_by_short_url"
	// ApiCmdMeetingListAdd apiCmd meeting_list_add — add an existing
	ApiCmdMeetingListAdd = "meeting_list_add"
	// ApiCmdMeetingInviteList apiCmd meeting_invite_list
	ApiCmdMeetingInviteList = "meeting_invite_list"
	// ApiCmdMeetingInviteAdd apiCmd meeting_invite_add
	ApiCmdMeetingInviteAdd = "meeting_invite_add"
	// ApiCmdMeetingInviteRemove apiCmd meeting_invite_remove
	ApiCmdMeetingInviteRemove = "meeting_invite_remove"
	// ApiCmdMeetingInviteReplace apiCmd meeting_invite_replace
	ApiCmdMeetingInviteReplace = "meeting_invite_replace"
	// ApiCmdMeetingList apiCmd meeting_list
	ApiCmdMeetingList = "meeting_list"
	// ApiCmdMeetingListEnded apiCmd meeting_list_ended
	ApiCmdMeetingListEnded = "meeting_list_ended"
	// ApiCmdMeetingSearch apiCmd meeting_search
	ApiCmdMeetingSearch = "meeting_search"
	// ApiCmdMeetingUpdate apiCmd meeting_update
	ApiCmdMeetingUpdate = "meeting_update"
	// ApiCmdMeetingAttachmentUploadAuth is the first step of the attachment
	// upload flow (request a COS pre-signed URL + file_id). Triggered
	// internally by `tmeet meeting create/update` when local files are
	// attached.
	ApiCmdMeetingAttachmentUploadAuth = "meeting_attachment_upload_auth"
	// ApiCmdMeetingAttachmentUploadNotify is the third step of the
	// attachment upload flow (notify the server that a pending file_id has
	// been finalized or aborted on COS).
	ApiCmdMeetingAttachmentUploadNotify = "meeting_attachment_upload_notify"
	// ApiCmdMeetingAttachmentDownload is the attachment download-address
	// endpoint backing `tmeet meeting attachment-download`.
	ApiCmdMeetingAttachmentDownload = "meeting_attachment_download"
	// ApiCmdRecordAddress apiCmd record_address
	ApiCmdRecordAddress = "record_address"
	// ApiCmdRecordList apiCmd record_list
	ApiCmdRecordList = "record_list"
	// ApiCmdRecordSearch apiCmd record_search
	ApiCmdRecordSearch = "record_search"
	// ApiCmdRecordSmartMinutes apiCmd record_smart_minutes
	ApiCmdRecordSmartMinutes = "record_smart_minutes"
	// ApiCmdRecordSmartTodos apiCmd record_smart_todos
	ApiCmdRecordSmartTodos = "record_smart_todos"
	// ApiCmdRecordTranscriptGet apiCmd record_transcript_get
	ApiCmdRecordTranscriptGet = "record_transcript_get"
	// ApiCmdRecordTranscriptParagraphs apiCmd record_transcript_paragraphs
	ApiCmdRecordTranscriptParagraphs = "record_transcript_paragraphs"
	// ApiCmdRecordTranscriptSearch apiCmd record_transcript_search
	ApiCmdRecordTranscriptSearch = "record_transcript_search"
	// ApiCmdRecordTranscriptListByUrl apiCmd record_transcript_list_by_url
	ApiCmdRecordTranscriptListByUrl = "record_transcript_list_by_url"
	// ApiCmdRecordSmartMinutesListByUrl apiCmd record_smart_minutes_list_by_url
	ApiCmdRecordSmartMinutesListByUrl = "record_smart_minutes_list_by_url"
	// ApiCmdRecordPermissionApplyPrepare apiCmd record_permission_apply_prepare
	ApiCmdRecordPermissionApplyPrepare = "record_permission_apply_prepare"
	// ApiCmdRecordPermissionApplyCommit apiCmd record_permission_apply_commit
	ApiCmdRecordPermissionApplyCommit = "record_permission_apply_commit"

	// ApiCmdRecordModifySharingConfig apiCmd record_modify_sharing_config
	ApiCmdRecordModifySharingConfig = "record_modify_sharing_config"
	// ApiCmdRecordQuerySharingConfig apiCmd record_query_sharing_config
	ApiCmdRecordQuerySharingConfig = "record_query_sharing_config"
	// ApiCmdRecordBatchAddGrantUsers apiCmd record_batch_add_grant_users
	ApiCmdRecordBatchAddGrantUsers = "record_batch_add_grant_users"
	// ApiCmdRecordBatchRemGrantUsers apiCmd record_batch_rem_grant_users
	ApiCmdRecordBatchRemGrantUsers = "record_batch_rem_grant_users"
	// ApiCmdRecordGetGrantedUserList apiCmd record_get_granted_user_list
	ApiCmdRecordGetGrantedUserList = "record_get_granted_user_list"
	// ApiCmdRecordSetParticipantPermission apiCmd record_set_participant_permission
	ApiCmdRecordSetParticipantPermission = "record_set_participant_permission"
	// ApiCmdRecordGetParticipantPermission apiCmd record_get_participant_permission
	ApiCmdRecordGetParticipantPermission = "record_get_participant_permission"

	// ApiCmdRecordQuerySmartConfig apiCmd record_query_smart_config
	ApiCmdRecordQuerySmartConfig = "record_query_smart_config"
	// ApiCmdRecordModifySmartConfig apiCmd record_modify_smart_config
	ApiCmdRecordModifySmartConfig = "record_modify_smart_config"

	// ApiCmdRecordRecordingTimeline apiCmd record_recording_timeline
	ApiCmdRecordRecordingTimeline = "record_recording_timeline"

	// ApiCmdReportParticipants apiCmd report_participants
	ApiCmdReportParticipants = "report_participants"
	// ApiCmdReportWaitingRoomLog apiCmd report_waiting_room_log
	ApiCmdReportWaitingRoomLog = "report_waiting_room_log"
	// ApiCmdReportParticipantsExport apiCmd report_participants_export
	ApiCmdReportParticipantsExport = "report_participants_export"
	// ApiCmdReportJobResult apiCmd report_job_result
	ApiCmdReportJobResult = "report_job_result"

	// ApiCmdContactSearch apiCmd contact_search
	ApiCmdContactSearch = "contact_search"
	// ApiCmdContactLookupByPhone apiCmd contact_lookup_by_phone
	ApiCmdContactLookupByPhone = "contact_lookup_by_phone"
	// ApiCmdContactLookupByEmail apiCmd contact_lookup_by_email
	ApiCmdContactLookupByEmail = "contact_lookup_by_email"

	// ApiCmdControlCall apiCmd control_call
	ApiCmdControlCall = "control_call"
	// ApiCmdControlKick apiCmd control_kick
	ApiCmdControlKick = "control_kick"
	// ApiCmdControlWaitingRoom apiCmd control_waiting_room
	ApiCmdControlWaitingRoom = "control_waiting_room"

	// ApiCmdTshootLogUpload apiCmd tshoot_log_upload.
	// Covers the two-step log upload flow (fetch upload token + notify
	// upload complete) triggered by `tmeet-cli tshoot log --upload`.
	ApiCmdTshootLogUpload = "tshoot_log_upload"
	// ApiCmdTshootFeedback apiCmd tshoot_feedback
	ApiCmdTshootFeedback = "tshoot_feedback"

	// ApiCmdMinuteSearch apiCmd minute_search
	ApiCmdMinuteSearch = "minute_search"
	// ApiCmdMinuteGet apiCmd minute_get
	ApiCmdMinuteGet = "minute_get"
	// ApiCmdMinuteGetTransient apiCmd minute_get_transient
	ApiCmdMinuteGetTransient = "minute_get_transient"

	// ApiCmdAppInfoSet apiCmd app_info_set
	ApiCmdAppInfoSet = "app_info_set"
	// ApiCmdAppInfoGet apiCmd app_info_get
	ApiCmdAppInfoGet = "app_info_get"

	// ApiCmdUpdateCheck apiCmd update_check — surfaces the server-side
	// handler for `tmeet update check` (and the --force refresh path).
	ApiCmdUpdateCheck = "update_check"
	// ApiCmdUpdateSet apiCmd update_set — the preference-report call made
	// by `tmeet update set --preference ...`.
	ApiCmdUpdateSet = "update_set"
	// ApiCmdUpdateRun apiCmd update_run — surfaces the version-info fetch
	// performed by `tmeet update run` when the local cache is cold.
	ApiCmdUpdateRun = "update_run"
)

// APISchema defines the api schema.
type APISchema struct {
	CompactFields []string              `json:"compact_fields,omitempty"` // compact fields
	CompactSchema []*APICompactSchema   `json:"compact_schema,omitempty"` // compact schema
	CacheConfig   *APISchemaCacheConfig `json:"cache_config,omitempty"`   // cache config
}

// APICompactSchema defines the api compact schema.
type APICompactSchema struct {
	FieldName    string `json:"field_name,omitempty"`    // file name
	FieldType    string `json:"field_type,omitempty"`    // file type
	FieldDesc    string `json:"field_desc,omitempty"`    // file desc
	IsRequired   bool   `json:"is_required,omitempty"`   // is required
	DefaultValue string `json:"default_value,omitempty"` // default value
}

// APISchemaCacheConfig defines the api schema cache config.
type APISchemaCacheConfig struct {
	TTL    int32 `json:"ttl,omitempty"`    // ttl
	Switch bool  `json:"switch,omitempty"` // switch
}

// GetAPISchema gets the api schema.
//
// The result is cached on local disk under <config-dir>/cache/schema/ when
// the server-side CacheConfig explicitly enables caching. A fresh hit is
// returned directly without any network I/O; on miss / expiration / a
// corrupted cache file, the request falls back to the remote endpoint. Any
// cache-layer failure (read error, write error, lock contention, etc.) is
// logged but never surfaces to the caller: the caller's contract is still
// "return a valid APISchema or a concrete error from the remote call".
func GetAPISchema(cxt context.Context, apiCmd string, tmeet *internal.Tmeet) (*APISchema, error) {
	if schema, ok := loadSchemaCache(cxt, apiCmd); ok {
		return schema, nil
	}

	schema, err := fetchAndCacheSchema(cxt, apiCmd, tmeet)
	if err != nil {
		return nil, err
	}
	return schema, nil
}

// fetchSchemaFromRemote issues the actual HTTP call that backs
// GetAPISchema. It deliberately contains zero cache logic so that callers
// which need a guaranteed remote refresh (e.g. unit tests, future admin
// commands) can target it directly without disturbing the cache layer.
func fetchSchemaFromRemote(ctx context.Context, apiCmd string, tmeet *internal.Tmeet) (*APISchema, error) {
	queryParams := thttp.QueryParams{}
	queryParams.Set("operator_id", tmeet.UserConfig.OpenId)
	queryParams.Set("operator_id_type", "2") // OpenId
	queryParams.Set("cmd", apiCmd)
	queryParams.Set("source", "CLI") // fixed

	req := &thttp.Request{
		ApiURI:      "/v1/api/compact-schema",
		QueryParams: queryParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return nil, err
	}

	apiSchema := &APISchema{}
	err = json.Unmarshal([]byte(rsp.Data), apiSchema)
	if err != nil {
		log.Errorf(ctx, "unmarshal api schema failed, err: %v", err)
		return nil, err
	}
	return apiSchema, nil
}
