package http

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func partnersHandler(
	w http.ResponseWriter,
	r *http.Request,
	partners PartnerReader,
) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	results, err := partners.ListPartners(ctx)
	if err != nil {
		log.Printf("list partners: %v", err)
		http.Error(w, "failed to list partners", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(results)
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
