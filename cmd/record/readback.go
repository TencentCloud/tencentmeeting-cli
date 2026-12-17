package record

import (
	"context"
	"fmt"
	"net/http"

	"tmeet/internal"
	"tmeet/internal/core/thttp"
	restProxy "tmeet/internal/proxy/rest-proxy"
)

// fetchRecordSmartConfig performs a plain GET of one record file's smart
// recording config and returns the raw response data. It mirrors the request
// issued by `record access --action settings` so the read-back output stays
// consistent with a direct query.
func fetchRecordSmartConfig(ctx context.Context, tmeet *internal.Tmeet, recordFileID string) (string, error) {
	queryParams := thttp.QueryParams{}
	queryParams.Set("operator_id", tmeet.UserConfig.OpenId)
	queryParams.Set("operator_id_type", "2") // OpenId
	queryParams.Set("record_file_id", recordFileID)

	req := &thttp.Request{
		ApiURI:      "/v1/mcp/records/smart-config",
		QueryParams: queryParams,
	}
	rsp, err := restProxy.RequestProxy(ctx, http.MethodGet, tmeet, req)
	if err != nil {
		return "", fmt.Errorf("fetch smart config of record file %s: %w", recordFileID, err)
	}
	return rsp.Data, nil
}
