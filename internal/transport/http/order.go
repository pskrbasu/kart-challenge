package httptransport

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"kart-challenge/internal/api"
	"kart-challenge/internal/domain"
	"kart-challenge/internal/service/pricing"
	"kart-challenge/internal/util"
)

func orderHandler(logger *slog.Logger, svc *pricing.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST allowed")
			return
		}

		var reqDTO api.OrderReqDTO
		if err := json.NewDecoder(r.Body).Decode(&reqDTO); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
			return
		}

		req := api.FromOrderReqDTO(reqDTO)
		totals, err := svc.Calculate(req)
		if err != nil {
			switch err {
			case pricing.ErrInvalidQuantity:
				writeError(w, http.StatusUnprocessableEntity, "validation_error", "quantity must be > 0 and items non-empty")
				return
			case pricing.ErrProductNotFound:
				writeError(w, http.StatusUnprocessableEntity, "validation_error", "product not found")
				return
			default:
				logger.Error("order_calculate_error", slog.Any("err", err))
				writeError(w, http.StatusInternalServerError, "internal_error", "unexpected error")
				return
			}
		}

		// Build domain.Order for DTO mapping
		ord := domain.Order{
			ID:            util.NewUUIDv4(),
			Items:         req.Items,
			Products:      totals.Products,
			SubtotalCents: totals.SubtotalCents,
			DiscountCents: totals.DiscountCents,
			TotalCents:    totals.TotalCents,
		}

		writeJSON(w, http.StatusOK, api.ToOrderDTO(ord))
	})
}
