package httpapi

import (
	"log/slog"
	"net/http"
	"slices"
	"time"
	"uuid"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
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
	mux.HandleFunc("GET /api/cities", h.listCities)
	mux.HandleFunc("POST /api/campaigns", h.createCampaign)
	mux.HandleFunc("GET /api/campaigns", h.listCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}", h.findCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}/name", h.changeName)
	mux.HandleFunc("PUT /api/campaigns/{id}/brief", h.changeBrief)
	mux.HandleFunc("POST /api/campaigns/{id}/segment", h.generateSegment)
	mux.HandleFunc("PATCH /api/campaigns/{id}/segment", h.changeSegment)
	mux.HandleFunc("POST /api/campaigns/{id}/audience", h.refreshAudience)
	mux.HandleFunc("POST /api/campaigns/{id}/content", h.generateContent)
	mux.HandleFunc("PUT /api/campaigns/{id}/content", h.changeContent)
	mux.HandleFunc("PUT /api/campaigns/{id}/channels", h.changeChannels)
	mux.HandleFunc("GET /api/campaigns/{id}/previews", h.listPreviews)
	mux.HandleFunc("POST /api/campaigns/{id}/approval", h.approveCampaign)
}

type createRequest struct {
	Brief string `json:"brief"`
}

type versionRequest struct {
	Version int `json:"version"`
}

type nameRequest struct {
	versionRequest
	Name string `json:"name"`
}

type briefRequest struct {
	versionRequest
	Brief string `json:"brief"`
}

type conditionsRequest struct {
	versionRequest
	Conditions []segment.Condition `json:"conditions"`
}

type contentRequest struct {
	versionRequest
	content.Texts
}

type channelsRequest struct {
	versionRequest
	Channels []delivery.Channel `json:"channels"`
}

type approvalRequest struct {
	versionRequest
	// ScheduledAt must be null until scheduled sending exists: a date must not be ignored silently.
	ScheduledAt *time.Time `json:"scheduledAt"`
}

func (v versionRequest) isVersionGiven() bool { return v.Version > 0 }

type campaignSummary struct {
	ID        string          `json:"id"`
	Name      *string         `json:"name"`
	Status    campaign.Status `json:"status"`
	Brief     string          `json:"brief"`
	CreatedAt time.Time       `json:"createdAt"`
}

type campaignResponse struct {
	ID               string                     `json:"id"`
	Name             *string                    `json:"name"`
	Version          int                        `json:"version"`
	Status           campaign.Status            `json:"status"`
	Brief            string                     `json:"brief"`
	Segment          *segmentResponse           `json:"segment"`
	Audience         *audienceResponse          `json:"audience"`
	Content          *content.Texts             `json:"content"`
	LimitReport      *content.LimitReport       `json:"limitReport"`
	ApprovalBlockers []campaign.ApprovalBlocker `json:"approvalBlockers"`
	Warnings         []campaign.Warning         `json:"warnings"`
	Channels         []delivery.Channel         `json:"channels"`
	CreatedAt        time.Time                  `json:"createdAt"`
	ApprovedAt       *time.Time                 `json:"approvedAt"`
}

type segmentResponse struct {
	Outcome               segment.Outcome     `json:"outcome"`
	Conditions            []segment.Condition `json:"conditions"`
	Description           string              `json:"description"`
	UnsupportedRequests   []string            `json:"unsupportedRequests"`
	ClarificationQuestion *string             `json:"clarificationQuestion"`
	Phrases               segment.Phrases     `json:"phrases"`
}

type audienceResponse struct {
	Matched      int       `json:"matched"`
	SMS          int       `json:"sms"`
	Email        int       `json:"email"`
	CalculatedAt time.Time `json:"calculatedAt"`
	// RemovedAtApproval is null for a draft.
	RemovedAtApproval *int `json:"removedAtApproval"`
	// LengthGroups let the page count characters while the marketer types. Null after the approval.
	LengthGroups []content.LengthGroup `json:"lengthGroups"`
}

// previewResponse has no text for a channel that is closed or that the person gave no consent for.
type previewResponse struct {
	UserID    int64         `json:"userId"`
	FirstName string        `json:"firstName"`
	LastName  string        `json:"lastName"`
	City      string        `json:"city"`
	SMS       *smsPreview   `json:"sms"`
	Email     *emailPreview `json:"email"`
}

type smsPreview struct {
	Body string `json:"body"`
}

type emailPreview struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (h *CampaignHandler) listCities(w http.ResponseWriter, r *http.Request) {
	cities, err := h.service.ListCities(r.Context())
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	// append keeps an empty list as [] instead of null.
	writeJSON(w, h.logger, http.StatusOK, append([]string{}, cities...))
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
		response[i] = campaignSummary{ID: summary.ID, Name: summary.Name, Status: summary.Status, Brief: summary.Brief, CreatedAt: summary.CreatedAt.UTC()}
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

func (h *CampaignHandler) changeName(w http.ResponseWriter, r *http.Request) {
	var request nameRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	changed, err := h.service.ChangeName(r.Context(), campaignID, request.Version, request.Name)
	h.writeCampaign(w, r, http.StatusOK, changed, err)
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

func (h *CampaignHandler) generateContent(w http.ResponseWriter, r *http.Request) {
	var request versionRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	stream := &contentStream{eventStream{writer: w, logger: h.logger}}
	generated, err := h.service.GenerateContent(r.Context(), campaignID, request.Version, stream)
	switch {
	case err == nil:
		stream.send(eventCompleted, newCampaignResponse(generated))
	case r.Context().Err() != nil:
		// The browser is gone: nobody reads an answer, and leaving the page is not a failure.
	case stream.isStarted:
		_, failure := describeError(r, h.logger, err)
		stream.send(eventFailed, failure)
	default:
		writeError(w, r, h.logger, err)
	}
}

func (h *CampaignHandler) changeContent(w http.ResponseWriter, r *http.Request) {
	var request contentRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	changed, err := h.service.ChangeContent(r.Context(), campaignID, request.Version, request.Texts)
	h.writeCampaign(w, r, http.StatusOK, changed, err)
}

func (h *CampaignHandler) changeChannels(w http.ResponseWriter, r *http.Request) {
	var request channelsRequest
	campaignID, err := readChange(w, r, &request)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	changed, err := h.service.ChangeChannels(r.Context(), campaignID, request.Version, request.Channels)
	h.writeCampaign(w, r, http.StatusOK, changed, err)
}

func (h *CampaignHandler) approveCampaign(w http.ResponseWriter, r *http.Request) {
	var request approvalRequest
	campaignID, err := readChange(w, r, &request)
	if err == nil && request.ScheduledAt != nil {
		err = errRequestInvalid
	}
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	approved, err := h.service.ApproveCampaign(r.Context(), campaignID, request.Version)
	h.writeCampaign(w, r, http.StatusOK, approved, err)
}

func (h *CampaignHandler) listPreviews(w http.ResponseWriter, r *http.Request) {
	campaignID, err := readCampaignID(r)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	previews, err := h.service.ListPreviews(r.Context(), campaignID)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	response := make([]previewResponse, len(previews))
	for i, preview := range previews {
		response[i] = newPreviewResponse(preview)
	}
	writeJSON(w, h.logger, http.StatusOK, response)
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

func (h *CampaignHandler) writeCampaign(w http.ResponseWriter, r *http.Request, httpStatus int, stored campaign.Campaign, err error) {
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, h.logger, httpStatus, newCampaignResponse(stored))
}

func newCampaignResponse(stored campaign.Campaign) campaignResponse {
	response := campaignResponse{
		ID: stored.ID, Name: stored.Name, Version: stored.Version, Status: stored.Status, Brief: stored.Brief,
		LimitReport: stored.CheckLimits(), ApprovalBlockers: stored.FindApprovalBlockers(), Warnings: stored.FindWarnings(),
		Channels: stored.Channels, CreatedAt: stored.CreatedAt.UTC(),
	}
	if stored.ApprovedAt != nil {
		response.ApprovedAt = new(stored.ApprovedAt.UTC())
	}
	if rule := stored.Segment; rule != nil {
		phrases := rule.Phrases()
		response.Segment = &segmentResponse{
			Outcome:    rule.Outcome(),
			Conditions: rule.Conditions(),
			// append keeps an empty list as [] instead of null.
			UnsupportedRequests: append([]string{}, rule.UnsupportedRequests()...),
			Description:         rule.Describe(),
			Phrases: segment.Phrases{
				Everyone: append([]string{}, phrases.Everyone...), Offer: append([]string{}, phrases.Offer...),
				Tone: append([]string{}, phrases.Tone...), Unsupported: append([]string{}, phrases.Unsupported...),
			},
		}
		if question := rule.ClarificationQuestion(); question != "" {
			response.Segment.ClarificationQuestion = &question
		}
	}
	if audience := stored.Audience; audience != nil {
		response.Audience = &audienceResponse{
			Matched: audience.Matched, SMS: audience.SMS, Email: audience.Email, CalculatedAt: audience.CalculatedAt.UTC(),
			RemovedAtApproval: audience.RemovedAtApproval,
		}
		if stored.Status == campaign.StatusDraft {
			response.Audience.LengthGroups = content.GroupByLength(stored.Recipients)
		}
	}
	if stored.Content != nil {
		texts := stored.Content.Texts()
		response.Content = &texts
	}
	return response
}

func newPreviewResponse(preview composer.Preview) previewResponse {
	recipient, texts := preview.Recipient, preview.Texts
	response := previewResponse{
		UserID: recipient.UserID, FirstName: recipient.FirstName, LastName: recipient.LastName, City: recipient.City,
	}
	if slices.Contains(preview.Channels, delivery.ChannelSMS) {
		response.SMS = &smsPreview{Body: texts.SMSBody}
	}
	if slices.Contains(preview.Channels, delivery.ChannelEmail) {
		response.Email = &emailPreview{Subject: texts.EmailSubject, Body: texts.EmailBody}
	}
	return response
}
