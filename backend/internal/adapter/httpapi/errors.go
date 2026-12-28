package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details"`
}

type approvalBlockedDetails struct {
	ApprovalBlockers []campaign.ApprovalBlocker `json:"approvalBlockers"`
	LimitReport      *content.LimitReport       `json:"limitReport"`
}

type apiError struct {
	cause      error
	httpStatus int
	code       string
	message    string
}

var internalError = apiError{nil, http.StatusInternalServerError, "internalError", messageInternalError}

// apiErrors is the error table of docs/api.md, section 7.
var apiErrors = []apiError{
	{errRequestInvalid, http.StatusBadRequest, "requestInvalid", messageRequestInvalid},
	{errOriginNotAllowed, http.StatusForbidden, "originNotAllowed", messageOriginNotAllowed},
	{campaign.ErrNotFound, http.StatusNotFound, "notFound", messageNotFound},
	{delivery.ErrPersonNotFound, http.StatusNotFound, "notFound", messagePersonNotFound},
	{campaign.ErrVersionConflict, http.StatusConflict, "versionConflict", messageVersionConflict},
	{campaign.ErrNotEditable, http.StatusConflict, "campaignNotEditable", messageCampaignNotEditable},
	{campaign.ErrBriefInvalid, http.StatusUnprocessableEntity, "briefInvalid", messageBriefInvalid},
	{campaign.ErrNameInvalid, http.StatusUnprocessableEntity, "nameInvalid", messageNameInvalid},
	{campaign.ErrSegmentMissing, http.StatusUnprocessableEntity, "segmentRequired", messageSegmentRequired},
	{segment.ErrChangeNotAllowed, http.StatusUnprocessableEntity, "conditionChangeNotAllowed", messageConditionChangeNotAllowed},
	{segment.ErrInvalidRule, http.StatusUnprocessableEntity, "conditionInvalid", messageConditionInvalid},
	{content.ErrInvalid, http.StatusUnprocessableEntity, "contentInvalid", messageContentInvalid},
	{delivery.ErrChannelsInvalid, http.StatusUnprocessableEntity, "channelsInvalid", messageChannelsInvalid},
	{composer.ErrModelRefused, http.StatusUnprocessableEntity, "llmRefused", messageLLMRefused},
	{composer.ErrModelOutputInvalid, http.StatusBadGateway, "llmOutputInvalid", messageLLMOutputInvalid},
	{composer.ErrModelUnavailable, http.StatusBadGateway, "llmUnavailable", messageLLMUnavailable},
	{composer.ErrModelKeyRejected, http.StatusBadGateway, "llmKeyRejected", messageLLMKeyRejected},
	{composer.ErrModelRequestRejected, http.StatusBadGateway, "llmRequestRejected", messageLLMRequestRejected},
	{composer.ErrModelLimitReached, http.StatusTooManyRequests, "llmLimitReached", messageLLMLimitReached},
}

func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	httpStatus, response := describeError(r, logger, err)
	writeJSON(w, logger, httpStatus, response)
}

// describeError hides the internal details of err from the marketer and logs an unexpected one.
func describeError(r *http.Request, logger *slog.Logger, err error) (int, errorResponse) {
	var blocked *campaign.ApprovalBlockedError
	if errors.As(err, &blocked) {
		return http.StatusUnprocessableEntity, errorResponse{errorDetail{
			Code: "approvalBlocked", Message: messageApprovalBlocked,
			Details: approvalBlockedDetails{ApprovalBlockers: blocked.Blockers, LimitReport: blocked.LimitReport},
		}}
	}
	response := internalError
	for _, known := range apiErrors {
		if errors.Is(err, known.cause) {
			response = known
			break
		}
	}
	if response.httpStatus >= http.StatusInternalServerError {
		logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	return response.httpStatus, errorResponse{errorDetail{Code: response.code, Message: response.message}}
}
