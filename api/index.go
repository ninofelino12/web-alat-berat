package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"

	"heavy-equipment-app/models"

	discord "github.com/felinonino500-maker/felino-mod/discord"
)

var (
	mu           sync.Mutex
	equipments   []models.Equipment
	maintenances []models.MaintenanceLog
	rentals      []models.RentalOrder
	discordClient *discord.Client
)

func init() {
	_ = godotenv.Load(".env")

	equipments = []models.Equipment{
		{ID: "EQ-001", Name: "Excavator CAT 320", Category: "Excavator", Status: "available", DailyRate: 5000000, HourMeter: 1240.5, FuelLevel: 85, Location: "Site A"},
		{ID: "EQ-002", Name: "Bulldozer Komatsu D65", Category: "Bulldozer", Status: "rented", DailyRate: 4500000, HourMeter: 2310.0, FuelLevel: 60, Location: "Site B"},
		{ID: "EQ-003", Name: "Crane Liebherr LTM", Category: "Crane", Status: "maintenance", DailyRate: 7000000, HourMeter: 890.0, FuelLevel: 40, Location: "Workshop"},
	}
	maintenances = []models.MaintenanceLog{}
	rentals = []models.RentalOrder{}

	if c, err := discord.NewFromEnv(); err == nil {
		discordClient = c
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func notifyDiscord(message string) {
	if discordClient == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = discordClient.SendMessage(ctx, message)
	}()
}

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := strings.TrimSuffix(strings.Trim(r.URL.Path, "/"), "/")
	// Vercel may prefix with api; normalize.
	if strings.HasPrefix(path, "api/") {
		path = strings.TrimPrefix(path, "api/")
	}

	switch {
	case path == "equipments" && r.Method == http.MethodGet:
		mu.Lock()
		data := append([]models.Equipment(nil), equipments...)
		mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"data": data})

	case path == "monitoring" && r.Method == http.MethodGet:
		mu.Lock()
		total := len(equipments)
		telemetry := make([]models.Telemetry, 0, total)
		for _, e := range equipments {
			telemetry = append(telemetry, models.Telemetry{
				ID:        e.ID,
				Name:      e.Name,
				HourMeter: e.HourMeter,
				FuelLevel: e.FuelLevel,
				Location:  e.Location,
			})
		}
		mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"total_units": total,
			"telemetry":   telemetry,
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		})

	case path == "maintenance" && r.Method == http.MethodGet:
		mu.Lock()
		data := append([]models.MaintenanceLog(nil), maintenances...)
		mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"data": data})

	case path == "maintenance" && r.Method == http.MethodPost:
		var in models.MaintenanceLog
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if in.Status == "" {
			in.Status = "scheduled"
		}
		if in.Type == "" {
			in.Type = "preventive"
		}
		in.ID = "MT-" + time.Now().UTC().Format("150405")
		mu.Lock()
		maintenances = append(maintenances, in)
		mu.Unlock()
		notifyDiscord(fmt.Sprintf("Maintenance baru: %s (%s)", in.ID, in.Description))
		writeJSON(w, http.StatusCreated, in)

	case path == "rentals" && r.Method == http.MethodPost:
		var in models.RentalOrder
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		in.ID = "RNT-" + time.Now().UTC().Format("150405")
		in.Status = "active"
		mu.Lock()
		rentals = append(rentals, in)
		mu.Unlock()
		notifyDiscord(fmt.Sprintf("Rental baru: %s (%s)", in.ID, in.Customer))
		writeJSON(w, http.StatusCreated, in)

	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	}
}
