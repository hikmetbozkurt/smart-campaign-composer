package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const (
	deliveriesPerPage = 50

	cursorSeparator = "_"
	// cursorTimeBits holds the microseconds of every year up to 2112, and nothing that PostgreSQL refuses.
	cursorTimeBits = 53

	eventProgress streamEvent = "progress"
)

// Tracker knows what happens to a campaign after its approval.
type Tracker interface {
	ReadProgress(ctx context.Context, campaignID string) (campaign.Progress, error)
	// ListDeliveries returns up to limit deliveries. Changes during the sending never hide one from a later page.
	ListDeliveries(ctx context.Context, campaignID string, filter delivery.Filter, limit int) ([]delivery.Record, error)
	ChangeConsent(ctx context.Context, userID int64, channel delivery.Channel, isGranted bool) error
}

// TrackingHandler shows the sending of a campaign (docs/api.md, sections 3.2 and 6.2).
type TrackingHandler struct {
	tracker          Tracker
	progressInterval time.Duration
	stopping         <-chan struct{}
	logger           *slog.Logger
}

// NewTrackingHandler creates a TrackingHandler. The live streams end when stopping is closed: they would
// otherwise hold up the end of the process. The browsers connect again.
func NewTrackingHandler(tracker Tracker, progressInterval time.Duration, stopping <-chan struct{}, logger *slog.Logger) *TrackingHandler {
	return &TrackingHandler{tracker: tracker, progressInterval: progressInterval, stopping: stopping, logger: logger}
}

// RegisterRoutes adds the tracking endpoints to mux.
func (h *TrackingHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/campaigns/{id}/events", h.streamProgress)
	mux.HandleFunc("GET /api/campaigns/{id}/deliveries", h.listDeliveries)
	mux.HandleFunc("PUT /api/users/{id}/consents/{channel}", h.changeConsent)
}

type progressResponse struct {
	Status   campaign.Status                              `json:"status"`
	Channels map[delivery.Channel]channelProgressResponse `json:"channels"`
}

type channelProgressResponse struct {
	Queued        int        `json:"queued"`
	Sending       int        `json:"sending"`
	Sent          int        `json:"sent"`
	Failed        int        `json:"failed"`
	Skipped       int        `json:"skipped"`
	Unknown       int        `json:"unknown"`
	SentPerSecond int        `json:"sentPerSecond"`
	PausedUntil   *time.Time `json:"pausedUntil"`
}

type deliveriesResponse struct {
	Deliveries []deliveryResponse `json:"deliveries"`
	// NextCursor is null on the last page.
	NextCursor *string `json:"nextCursor"`
}

type deliveryResponse struct {
	ID           string           `json:"id"`
	UserID       int64            `json:"userId"`
	FirstName    string           `json:"firstName"`
	LastName     string           `json:"lastName"`
	City         string           `json:"city"`
	Channel      delivery.Channel `json:"channel"`
	Status       delivery.Status  `json:"status"`
	StatusReason *delivery.Reason `json:"statusReason"`
	AttemptCount int              `json:"attemptCount"`
	HasConsent   bool             `json:"hasConsent"`
}

type consentBody struct {
	// IsGranted is a pointer: a missing value must not withdraw a consent.
	IsGranted *bool `json:"isGranted"`
}

func (h *TrackingHandler) streamProgress(w http.ResponseWriter, r *http.Request) {
	campaignID, err := readCampaignID(r)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	stream := &eventStream{writer: w, logger: h.logger}
	ticker := time.NewTicker(h.progressInterval)
	defer ticker.Stop()
	for {
		progress, err := h.tracker.ReadProgress(r.Context(), campaignID)
		switch {
		case r.Context().Err() != nil:
			return
		case err != nil && !stream.isStarted:
			writeError(w, r, h.logger, err)
			return
		case err != nil:
			// The browser connects again and gets a full state.
			h.logger.WarnContext(r.Context(), "live progress is interrupted", "error", err)
			return
		}
		stream.send(eventProgress, newProgressResponse(progress))
		if progress.Status.IsFinal() {
			return
		}
		select {
		case <-ticker.C:
		case <-r.Context().Done():
			return
		case <-h.stopping:
			return
		}
	}
}

func (h *TrackingHandler) listDeliveries(w http.ResponseWriter, r *http.Request) {
	campaignID, err := readCampaignID(r)
	var filter delivery.Filter
	if err == nil {
		filter, err = readFilter(r)
	}
	var records []delivery.Record
	if err == nil {
		// One more than the page shows whether another page follows.
		records, err = h.tracker.ListDeliveries(r.Context(), campaignID, filter, deliveriesPerPage+1)
	}
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	var response deliveriesResponse
	if len(records) > deliveriesPerPage {
		records = records[:deliveriesPerPage]
		response.NextCursor = new(formatCursor(records[deliveriesPerPage-1].Position()))
	}
	response.Deliveries = make([]deliveryResponse, len(records))
	for i, record := range records {
		response.Deliveries[i] = newDeliveryResponse(record)
	}
	writeJSON(w, h.logger, http.StatusOK, response)
}

func (h *TrackingHandler) changeConsent(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, r, h.logger, delivery.ErrPersonNotFound)
		return
	}
	channel := delivery.Channel(r.PathValue("channel"))
	if !isChannel(channel) {
		writeError(w, r, h.logger, errRequestInvalid)
		return
	}
	var body consentBody
	err = readJSON(w, r, &body)
	if err == nil && body.IsGranted == nil {
		err = errRequestInvalid
	}
	if err == nil {
		err = h.tracker.ChangeConsent(r.Context(), userID, channel, *body.IsGranted)
	}
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, body)
}

// readFilter refuses unknown values: an empty list would look like "nothing failed".
func readFilter(r *http.Request) (delivery.Filter, error) {
	query := r.URL.Query()
	filter := delivery.Filter{Status: delivery.Status(query.Get("status")), Channel: delivery.Channel(query.Get("channel"))}
	if filter.Status != "" && !slices.Contains(delivery.Statuses, filter.Status) || filter.Channel != "" && !isChannel(filter.Channel) {
		return delivery.Filter{}, errRequestInvalid
	}
	if cursor := query.Get("cursor"); cursor != "" {
		var err error
		if filter.After, err = parseCursor(cursor); err != nil {
			return delivery.Filter{}, errRequestInvalid
		}
	}
	return filter, nil
}

func formatCursor(position delivery.Position) string {
	return strconv.FormatInt(position.SortedAt.UnixMicro(), 10) + cursorSeparator + position.ID
}

func parseCursor(cursor string) (delivery.Position, error) {
	sortedAt, id, _ := strings.Cut(cursor, cursorSeparator)
	microseconds, err := strconv.ParseInt(sortedAt, 10, cursorTimeBits)
	if err != nil {
		return delivery.Position{}, err
	}
	deliveryID, err := uuid.Parse(id)
	if err != nil {
		return delivery.Position{}, err
	}
	return delivery.Position{SortedAt: time.UnixMicro(microseconds), ID: deliveryID.String()}, nil
}

func isChannel(channel delivery.Channel) bool {
	_, err := delivery.ParseChannels([]delivery.Channel{channel})
	return err == nil
}

func newProgressResponse(progress campaign.Progress) progressResponse {
	response := progressResponse{Status: progress.Status, Channels: map[delivery.Channel]channelProgressResponse{}}
	for channel, counts := range progress.Channels {
		if counts.PausedUntil != nil {
			counts.PausedUntil = new(counts.PausedUntil.UTC())
		}
		response.Channels[channel] = channelProgressResponse(counts)
	}
	return response
}

func newDeliveryResponse(record delivery.Record) deliveryResponse {
	response := deliveryResponse{
		ID: record.ID, UserID: record.UserID, FirstName: record.FirstName, LastName: record.LastName, City: record.City,
		Channel: record.Channel, Status: record.Status, AttemptCount: record.AttemptCount, HasConsent: record.HasConsent,
	}
	if record.Reason != "" {
		response.StatusReason = &record.Reason
	}
	return response
}
