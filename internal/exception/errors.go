package exception

import (
	"errors"
	"fmt"
)

// TmeetError represents a Tmeet error.
//
// Data is an optional structured payload. When the error reaches the failure
// envelope, it is rendered under `data`, letting a command that finishes with a
// non-zero exit code hand an Agent the structured diagnostics it produced
// (e.g. `event stop`'s per-result state / pid / hint) instead of flattening
// them into a message string. nil (the default) means "no data" and the
// envelope omits the key entirely.
//
// ExitCode is the process exit code this error maps to. Zero — the default for
// every pre-existing error — and 1 both mean "regular failure"; only values
// greater than 1 are honoured, so a command can express a more specific
// contract (2 = unhealthy bus state for `event status --fail-on-orphan` /
// `event stop`) without the root dispatcher knowing anything about that
// command family.
type TmeetError struct {
	Code     int
	Message  string
	Data     interface{}
	ExitCode int
}

func (e *TmeetError) Error() string {
	return e.Message
}

func (e *TmeetError) With(format string, args ...interface{}) error {
	message := fmt.Sprintf(format, args...)
	if e == nil || message == "" {
		return e
	}
	return &TmeetError{Code: e.Code, Message: message, Data: e.Data, ExitCode: e.ExitCode}
}

// WithData derives a copy carrying a structured payload for the failure
// envelope's `data` field.
func (e *TmeetError) WithData(data interface{}) *TmeetError {
	if e == nil {
		return nil
	}
	return &TmeetError{Code: e.Code, Message: e.Message, Data: data, ExitCode: e.ExitCode}
}

// WithExitCode derives a copy mapping to the given process exit code. Values
// of 0 and 1 are equivalent: both resolve to the regular failure code 1.
func (e *TmeetError) WithExitCode(code int) *TmeetError {
	if e == nil {
		return nil
	}
	return &TmeetError{Code: e.Code, Message: e.Message, Data: e.Data, ExitCode: code}
}

// NewTmeetError creates a new Tmeet error.
func NewTmeetError(code int, message string) *TmeetError {
	return &TmeetError{Code: code, Message: message}
}

// DataOf returns err's structured payload when it carries one, else nil.
// Errors that do not originate from a *TmeetError never carry data.
func DataOf(err error) interface{} {
	var tmeetErr *TmeetError
	if errors.As(err, &tmeetErr) {
		return tmeetErr.Data
	}
	return nil
}

// HintsOf 返回服务端额度错误的处理建议，其他错误返回 nil。
func HintsOf(err error) []string {
	var serverErr *ServerBusinessError
	if errors.As(err, &serverErr) && serverErr != nil && serverErr.Code == ServerCodeQuotaExceeded {
		return []string{"Your account has reached its quota for this feature. Check your account entitlements or retry after the quota resets."}
	}
	return nil
}

// ExitCodeOf resolves err to a process exit code: 1 for regular failures, or
// the TmeetError's ExitCode when it is greater than 1.
//
// Server-side business errors always map to 1 — an API rejecting the request is
// an ordinary command failure, not a special exit contract.
func ExitCodeOf(err error) int {
	var tmeetErr *TmeetError
	if errors.As(err, &tmeetErr) && tmeetErr.ExitCode > 1 {
		return tmeetErr.ExitCode
	}
	return 1
}

// Is checks whether two errors are equal.
func Is(err, target error) bool {
	var tmeetErr *TmeetError
	errOk := errors.As(err, &tmeetErr)
	var targetTmeetErr *TmeetError
	targetOk := errors.As(target, &targetTmeetErr)
	if !errOk || !targetOk {
		return errors.Is(err, target)
	}
	return tmeetErr.Code == targetTmeetErr.Code
}

// ServerBusinessError represents a business failure returned by the backend
// with a non-2xx HTTP status.
//
// It carries exactly what the envelope needs: the server's new_error_code and
// its human-readable message. There is deliberately no fallback to the legacy
// error_code and no extra payload, so an Agent sees one unambiguous code.
type ServerBusinessError struct {
	// Code is error_info.new_error_code. Zero means the body could not be
	// parsed; FromError then falls back to ClientCodeUnknown.
	Code    int
	Message string
}

func (e *ServerBusinessError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// FromError resolves an error into the (code, message) pair rendered in the
// failure envelope.
//
// Precedence:
//  1. *ServerBusinessError -> the server's new_error_code is passed through
//     verbatim (no client-side remapping).
//  2. *TmeetError -> its client-side code.
//  3. anything else -> ClientCodeUnknown with err.Error().
//
// A ServerBusinessError with a zero code, or one with an empty message, is
// treated as unparseable and degrades to ClientCodeUnknown so that we never
// pretend to know a business code we do not have.
func FromError(err error) (code int, message string) {
	if err == nil {
		return ClientCodeOk, ""
	}

	var serverErr *ServerBusinessError
	if errors.As(err, &serverErr) && serverErr.Code != 0 {
		return serverErr.Code, serverErr.Message
	}

	var tmeetErr *TmeetError
	if errors.As(err, &tmeetErr) {
		return tmeetErr.Code, tmeetErr.Message
	}

	return ClientCodeUnknown, err.Error()
}

var (
	// InvalidArgsError indicates invalid arguments.
	InvalidArgsError = NewTmeetError(ClientCodeInvalidArgs, "invalid args")
	// InitializeFailedError indicates initialization failure.
	InitializeFailedError = NewTmeetError(ClientCodeInitializeFailed, "initialize failed")
	// GetUserConfigUnknownError indicates an unknown error when retrieving user configuration.
	GetUserConfigUnknownError = NewTmeetError(ClientCodeGetUserConfigUnknown, "get user config unknown error, please retry later or use 'tmeet auth logout' and 'tmeet auth login'")
	// ParseUserConfigError indicates failure to parse user configuration.
	ParseUserConfigError = NewTmeetError(ClientCodeParseUserConfig, "parse user config error, please use 'tmeet auth logout' and 'tmeet auth login', then try again")
	// GetUserConfigEmptyError indicates the user configuration is empty.
	GetUserConfigEmptyError = NewTmeetError(ClientCodeGetUserConfigEmpty, "user config is empty, please use 'tmeet auth login'")
	// UserHasBeenInitializedError indicates the user has already been initialized and does not need to be re-initialized.
	UserHasBeenInitializedError = NewTmeetError(ClientCodeUserHasBeenInitialized, "user has been login, please use 'tmeet cmd [flags]' to use")
	// UserIdentityExpiredError indicates the user identity has expired.
	UserIdentityExpiredError = NewTmeetError(ClientCodeUserIdentityExpired, "user identity expired, please use 'tmeet auth login'")
	// LogoutFailedError indicates logout failure.
	LogoutFailedError = NewTmeetError(ClientCodeLogoutFailed, "logout failed, please retry later")

	// NetworkError indicates a network error.
	NetworkError = NewTmeetError(ClientCodeNetwork, "network error, please retry later")
	// InvalidRestApiMethodError indicates an invalid REST request method.
	InvalidRestApiMethodError = NewTmeetError(ClientCodeInvalidRestApiMethod, "invalid rest api method")
	// InvalidNormalApiMethodError indicates an invalid normal request method.
	InvalidNormalApiMethodError = NewTmeetError(ClientCodeInvalidNormalApiMethod, "invalid normal api method")
	// ResponseDecodeError indicates failure to decode the response.
	ResponseDecodeError = NewTmeetError(ClientCodeResponseDecode, "response decode error")
	// TokenExpiredError indicates the token has expired.
	TokenExpiredError = NewTmeetError(ClientCodeTokenExpired, "your token has been expired, please use 'tmeet auth login', and try again")
	// RefreshTokenFailedError indicates failure to refresh the token.
	RefreshTokenFailedError = NewTmeetError(ClientCodeRefreshTokenFailed, "refresh token failed, please use 'tmeet auth login', and try again")
	// RestBusinessError rest business error
	RestBusinessError = NewTmeetError(ClientCodeRestBusiness, "rest business error")
	// UploadToCosError upload to cos failed
	UploadToCosError = NewTmeetError(ClientUploadToCos, "upload to cos failed")
	// NotRetryRequestError not retry request error
	NotRetryRequestError = NewTmeetError(ClientNotRetryRequest, "not retry request error")

	// GetAuthCodeError indicates failure to obtain auth_code.
	GetAuthCodeError = NewTmeetError(ClientCodeGetAuthCode, "get auth_code failed, please try later")
	// AuthorizationTimeoutError indicates authorization timeout.
	AuthorizationTimeoutError = NewTmeetError(ClientCodeAuthorizationTimeout, "authorization timeout, please try 'tmeet auth login' again")
	// AuthorizationFailedError indicates authorization failure.
	AuthorizationFailedError = NewTmeetError(ClientCodeAuthorizationFailed, "authorization failed, please try 'tmeet auth login' again")

	// EventInternalError indicates an internal runtime error in event operations.
	EventInternalError = NewTmeetError(ClientCodeEventInternal, "event internal error")
	// EventBusError indicates a bus-level error.
	EventBusError = NewTmeetError(ClientCodeEventBus, "event bus error")
	// EventBusNotRunningError indicates the event bus is not running.
	EventBusNotRunningError = NewTmeetError(ClientCodeEventBusNotRunning, "event bus not running")
	// EventBusUnhealthyError indicates the command ran successfully but the bus
	// is in a state that needs operator action (orphan / stale_owner / refused /
	// errored). It maps to exit code 2 and carries the structured result under
	// the failure envelope's `data`; callers attach the payload with WithData and
	// the exit code with WithExitCode.
	EventBusUnhealthyError = NewTmeetError(ClientCodeEventBusUnhealthy, "event bus unhealthy")

	// UpdateLockError indicates failure to prepare or acquire the update lock.
	UpdateLockError = NewTmeetError(ClientCodeUpdateLock, "update lock error")
	// UpdateServerPayloadError indicates the server returned an invalid update payload (missing version or download URL).
	UpdateServerPayloadError = NewTmeetError(ClientCodeUpdateServerPayload, "update server payload invalid")
	// UpdateDownloadError indicates failure to download the update tarball from CDN.
	UpdateDownloadError = NewTmeetError(ClientCodeUpdateDownload, "update tarball download failed")
	// UpdateTempFileError indicates failure to create/sync/close the tempfile holding the downloaded tarball.
	UpdateTempFileError = NewTmeetError(ClientCodeUpdateTempFile, "update tempfile operation failed")
	// UpdateChecksumError indicates the downloaded tarball failed sha256 verification.
	UpdateChecksumError = NewTmeetError(ClientCodeUpdateChecksum, "update tarball checksum mismatch")
	// UpdateNpmMissingError indicates npm is required but not found in PATH.
	UpdateNpmMissingError = NewTmeetError(ClientCodeUpdateNpmMissing, "npm not found in PATH")
	// UpdateNpmInstallError indicates `npm install -g` failed or timed out.
	UpdateNpmInstallError = NewTmeetError(ClientCodeUpdateNpmInstall, "npm install failed")
	// UpdateExtractError indicates failure to extract the update archive (tar/gzip/path safety/size cap).
	UpdateExtractError = NewTmeetError(ClientCodeUpdateExtract, "update archive extract failed")
	// UpdateInstallError indicates failure during the staging/promote phase of the update install.
	UpdateInstallError = NewTmeetError(ClientCodeUpdateInstall, "update install failed")
	// UpdatePreferenceSaveError indicates failure to persist the update preference locally.
	UpdatePreferenceSaveError = NewTmeetError(ClientCodeUpdatePreferenceSave, "save update preference failed")
)
