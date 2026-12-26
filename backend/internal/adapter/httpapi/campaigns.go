package httpapi

import (
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// CampaignHandler answers the campaign requests of docs/api.md.
type CampaignHandler struct {
	service *composer.Service
	logger  *slog.Logger
}

// NewCampaignHandler creates a CampaignHandler.
func NewCampaignHandler(service *composer.Service, logger *slog.Logger) *CampaignHandler {
	return &CampaignHandler{service: service, logger: logger}
}

// RegisterRoutes adds the campaign endpoints to mux.
func (h *CampaignHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/campaigns", h.createCampaign)
	mux.HandleFunc("GET /api/campaigns", h.listCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}", h.findCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}/brief", h.changeBrief)
	mux.HandleFunc("POST /api/campaigns/{id}/segment", h.generateSegment)
	mux.HandleFunc("PATCH /api/campaigns/{id}/segment", h.changeSegment)
	mux.HandleFunc("POST /api/campaigns/{id}/audience", h.refreshAudience)
}

type createRequest struct {
	Brief string `json:"brief"`
}

type versionRequest struct {
	Version int `json:"version"`
}

type briefRequest struct {
	versionRequest
	Brief string `json:"brief"`
}

type conditionsRequest struct {
	versionRequest
	Conditions []segment.Condition `json:"conditions"`
}

func (v versionRequest) isVersionGiven() bool { return v.Version > 0 }

type campaignSummary struct {
	ID        string          `json:"id"`
	Status    campaign.Status `json:"status"`
	Brief     string          `json:"brief"`
	CreatedAt time.Time       `json:"createdAt"`
}

type campaignResponse struct {
	ID        string             `json:"id"`
	Version   int                `json:"version"`
	Status    campaign.Status    `json:"status"`
	Brief     string             `json:"brief"`
	Segment   *segmentResponse   `json:"segment"`
	Audience  *audienceResponse  `json:"audience"`
	Channels  []delivery.Channel `json:"channels"`
	CreatedAt time.Time          `json:"createdAt"`
}

type segmentResponse struct {
	Outcome               segment.Outcome     `json:"outcome"`
	Conditions            []segment.Condition `json:"conditions"`
	Description           string              `json:"description"`
	UnsupportedRequests   []string            `json:"unsupportedRequests"`
	ClarificationQuestion *string             `json:"clarificationQuestion"`
}

type audienceResponse struct {
	Matched      int       `json:"matched"`
	SMS          int       `json:"sms"`
	Email        int       `json:"email"`
	CalculatedAt time.Time `json:"calculatedAt"`
}

func (h *CampaignHandler) createCampaign(w http.ResponseWriter, r *http.Request) {
	var request createRequest
	if err := readJSON(w, r, &request); err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	created, err := h.service.CreateCampaign(r.Context(), request.Brief)
	h.writeCampaign(w, r, http.StatusCreated, created, err)
}

func (h *CampaignHandler) listCampaigns(w http.ResponseWriter, r *http.Request) {
	summaries, err := h.service.ListCampaigns(r.Context())
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	response := make([]campaignSummary, len(summaries))
	for i, summary := range summaries {
		response[i] = campaignSummary{ID: summary.ID, Status: summary.Status, Brief: summary.Brief, CreatedAt: summary.CreatedAt.UTC()}
	}
	writeJSON(w, h.logger, http.StatusOK, response)
}

func (h *CampaignHandler) findCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID, err := readCampaignID(r)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	found, err := h.service.FindCampaign(r.Context(), campaignID)
	h.writeCampaign(w, r, http.StatusOK, found, err)
}

func (h *CampaignHandler) changeBrief(w http.ResponseWriter, r *http.Request) {
	var request briefRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	changed, err := h.service.ChangeBrief(r.Context(), campaignID, request.Version, request.Brief)
	h.writeCampaign(w, r, http.StatusOK, changed, err)
}

func (h *CampaignHandler) generateSegment(w http.ResponseWriter, r *http.Request) {
	var request versionRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	generated, err := h.service.GenerateSegment(r.Context(), campaignID, request.Version)
	h.writeCampaign(w, r, http.StatusOK, generated, err)
}

func (h *CampaignHandler) changeSegment(w http.ResponseWriter, r *http.Request) {
	var request conditionsRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	changed, err := h.service.ChangeSegment(r.Context(), campaignID, request.Version, request.Conditions)
	h.writeCampaign(w, r, http.StatusOK, changed, err)
}

func (h *CampaignHandler) refreshAudience(w http.ResponseWriter, r *http.Request) {
	var request versionRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	refreshed, err := h.service.RefreshAudience(r.Context(), campaignID, request.Version)
	h.writeCampaign(w, r, http.StatusOK, refreshed, err)
}

// readChange reads a request that changes a campaign: its id from the path, its version from the body.
func readChange(w http.ResponseWriter, r *http.Request, request interface{ isVersionGiven() bool }) (string, error) {
	campaignID, err := readCampaignID(r)
	if err != nil {
		return "", err
	}
	if err := readJSON(w, r, request); err != nil {
		return "", err
	}
	if !request.isVersionGiven() {
		return "", errRequestInvalid
	}
	return campaignID, nil
}

// readCampaignID treats an id that cannot exist like one that does not exist.
func readCampaignID(r *http.Request) (string, error) {
	campaignID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return "", campaign.ErrNotFound
	}
	return campaignID.String(), nil
}

func (h *CampaignHandler) writeCampaign(w http.ResponseWriter, r *http.Request, httpStatus int, content campaign.Campaign, err error) {
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, h.logger, httpStatus, newCampaignResponse(content))
}

func newCampaignResponse(content campaign.Campaign) campaignResponse {
	response := campaignResponse{
		ID: content.ID, Version: content.Version, Status: content.Status, Brief: content.Brief,
		Channels: content.Channels, CreatedAt: content.CreatedAt.UTC(),
	}
	if rule := content.Segment; rule != nil {
		response.Segment = &segmentResponse{
			Outcome:    rule.Outcome(),
			Conditions: rule.Conditions(),
			// append keeps an empty list as [] instead of null.
			UnsupportedRequests: append([]string{}, rule.UnsupportedRequests()...),
			Description:         rule.Describe(),
		}
		if question := rule.ClarificationQuestion(); question != "" {
			response.Segment.ClarificationQuestion = &question
		}
	}
	if audience := content.Audience; audience != nil {
		response.Audience = &audienceResponse{
			Matched: audience.Matched, SMS: audience.SMS, Email: audience.Email, CalculatedAt: audience.CalculatedAt.UTC(),
		}
	}
	return response
}
