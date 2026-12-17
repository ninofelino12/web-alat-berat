package models

// Equipment merepresentasikan unit alat berat beserta status dan telemetri dasar.
type Equipment struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Category  string  `json:"category"`
	Status    string  `json:"status"` // available, rented, maintenance
	DailyRate float64 `json:"daily_rate"`
	HourMeter float64 `json:"hour_meter"`
	FuelLevel int     `json:"fuel_level"` // 0-100
	Location  string  `json:"location"`
}

// Telemetry merepresentasikan data telemetri per unit untuk monitoring.
type Telemetry struct {
	ID        string  `json:"id"`
	Name      string  `json:"name,omitempty"`
	HourMeter float64 `json:"hour_meter"`
	FuelLevel int     `json:"fuel_level"` // 0-100
	Location  string  `json:"location"`
}

// RentalOrder merepresentasikan transaksi penyewaan alat berat.
type RentalOrder struct {
	ID          string  `json:"id"`
	Customer    string  `json:"customer"`
	EquipmentID string  `json:"equipment_id,omitempty"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	TotalCost   float64 `json:"total_cost"`
	Status      string  `json:"status"` // active
}

// MaintenanceLog merepresentasikan jadwal/riwayat perawatan unit.
type MaintenanceLog struct {
	ID          string `json:"id"`
	EquipmentID string `json:"equipment_id,omitempty"`
	Type        string `json:"type"` // preventive, corrective
	Description string `json:"description"`
	ScheduledAt string `json:"scheduled_at"`
	Status      string `json:"status"` // scheduled, in_progress, done
}
