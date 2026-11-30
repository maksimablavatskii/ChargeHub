package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

func stationByIDHandler(
	w http.ResponseWriter,
	r *http.Request,
	stations StationReader,
) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid station id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	station, err := stations.GetStationByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrStationNotFound) {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}

		log.Printf("get station by id %d: %v", id, err)
		http.Error(w, "failed to get station", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(station)
	if err != nil {
		log.Printf("marshal json: %v", err)
		http.Error(w, "marshal json", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(data)
	if err != nil {
		log.Printf("write response: %v", err)
		return
	}

}
