package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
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
	{campaign.ErrNotFound, http.StatusNotFound, "notFound", messageNotFound},
	{campaign.ErrVersionConflict, http.StatusConflict, "versionConflict", messageVersionConflict},
	{campaign.ErrNotEditable, http.StatusConflict, "campaignNotEditable", messageCampaignNotEditable},
	{campaign.ErrBriefInvalid, http.StatusUnprocessableEntity, "briefInvalid", messageBriefInvalid},
	{campaign.ErrSegmentMissing, http.StatusUnprocessableEntity, "segmentRequired", messageSegmentRequired},
	{segment.ErrChangeNotAllowed, http.StatusUnprocessableEntity, "conditionChangeNotAllowed", messageConditionChangeNotAllowed},
	{segment.ErrInvalidRule, http.StatusUnprocessableEntity, "conditionInvalid", messageConditionInvalid},
	{composer.ErrModelRefused, http.StatusUnprocessableEntity, "llmRefused", messageLLMRefused},
	{composer.ErrModelOutputInvalid, http.StatusBadGateway, "llmOutputInvalid", messageLLMOutputInvalid},
	{composer.ErrModelUnavailable, http.StatusBadGateway, "llmUnavailable", messageLLMUnavailable},
}

func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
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
	writeJSON(w, logger, response.httpStatus, errorResponse{errorDetail{Code: response.code, Message: response.message}})
}
