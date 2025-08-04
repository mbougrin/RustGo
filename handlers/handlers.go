package handlers

import "C"
import (
	"StairlingTest/rustbindings"
	"fmt"
	"net/http"
	"strings"
)

func HandleRides(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ridesJSON := rustbindings.CallGetIngest()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ridesJSON)
}

func IngestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}
	
	file, header, err := r.FormFile("files")
	if err != nil {
		http.Error(w, "File not found in form", http.StatusBadRequest)
		return
	}
	defer file.Close()

	filename := header.Filename
	if strings.Contains(filename, ".json") {
		err = rustbindings.CallRustIngestJson(file)
	} else if strings.Contains(filename, ".csv") {
		err = rustbindings.CallRustIngestCsv(file)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ingest OK"))
}

func BalanceHandler(w http.ResponseWriter, r *http.Request) {
	driverID := r.URL.Query().Get("driver_id")
	period := r.URL.Query().Get("period")
	result := rustbindings.CallRustBalance(driverID, period)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
