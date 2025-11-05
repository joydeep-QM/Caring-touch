package scheduling

import "time"

// Appointment represents an appointment in the system
type Appointment struct {
	ID          string    `json:"id" db:"id"`
	PatientID   string    `json:"patient_id" db:"patient_id"`
	DoctorID    string    `json:"doctor_id" db:"doctor_id"`
	ClinicID    string    `json:"clinic_id" db:"clinic_id"`
	ScheduledAt time.Time `json:"scheduled_at" db:"scheduled_at"`
	Duration    int       `json:"duration" db:"duration"` // in minutes
	Status      string    `json:"status" db:"status"`     // confirmed, completed, cancelled, no_show
	Notes       string    `json:"notes" db:"notes"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CreateAppointmentRequest represents a request to create an appointment
type CreateAppointmentRequest struct {
	PatientID   string    `json:"patient_id" binding:"required"`
	DoctorID    string    `json:"doctor_id" binding:"required"`
	ClinicID    string    `json:"clinic_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	Duration    int       `json:"duration" binding:"required,min=15,max=240"`
	Notes       string    `json:"notes"`
}

// UpdateAppointmentRequest represents a request to update an appointment
type UpdateAppointmentRequest struct {
	ScheduledAt *time.Time `json:"scheduled_at"`
	Duration    *int       `json:"duration"`
	Status      *string    `json:"status"`
	Notes       *string    `json:"notes"`
}

// TimeSlot represents an available time slot
type TimeSlot struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// DoctorAvailability represents a doctor's availability
type DoctorAvailability struct {
	DoctorID   string     `json:"doctor_id"`
	Date       time.Time  `json:"date"`
	TimeSlots  []TimeSlot `json:"time_slots"`
}
