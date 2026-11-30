package http

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

func connectorsHandler(w http.ResponseWriter, r *http.Request, connectors ConnectorReader) {
	idStr := r.PathValue("id")

	stationID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || stationID <= 0 {
		http.Error(w, "invalid station id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	results, err := connectors.ListConnectorsByStationID(ctx, stationID)
	if err != nil {
		log.Printf("list connectors for station %d: %v", stationID, err)
		http.Error(w, "failed to list connectors", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(results)
	if err != nil {
		log.Printf("marshal connectors json: %v", err)
		http.Error(w, "failed to encode connectors", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(data)
	if err != nil {
		log.Printf("write response: %v", err)
		return
	}
}
