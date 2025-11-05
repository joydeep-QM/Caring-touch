package notification

import (
	"caring-touch/internal/shared/events"
)

// Module represents the notification module
type Module struct {
	// TODO: Add service
}

// Config holds module dependencies
type Config struct {
	EventBus          *events.Bus
	TwilioAccountSID  string
	TwilioAuthToken   string
	SendGridAPIKey    string
	FirebaseCredsPath string
}

// NewModule creates a new notification module
func NewModule(cfg Config) *Module {
	module := &Module{}

	// Subscribe to events
	// TODO: Implement event handlers
	cfg.EventBus.Subscribe(events.AppointmentCreated{}, module.OnAppointmentCreated)
	cfg.EventBus.Subscribe(events.PrescriptionIssued{}, module.OnPrescriptionIssued)

	return module
}

// OnAppointmentCreated handles appointment created events
func (m *Module) OnAppointmentCreated(event events.Event) {
	// TODO: Send notification for appointment creation
}

// OnPrescriptionIssued handles prescription issued events
func (m *Module) OnPrescriptionIssued(event events.Event) {
	// TODO: Send notification for prescription issued
}
