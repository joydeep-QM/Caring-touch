package events

import "time"

// Authentication Events

type UserRegistered struct {
	UserID    string
	Email     string
	Phone     string
	Role      string
	Timestamp time.Time
}

type UserLoggedIn struct {
	UserID    string
	IPAddress string
	UserAgent string
	Timestamp time.Time
}

type PasswordChanged struct {
	UserID    string
	Timestamp time.Time
}

// Appointment Events

type AppointmentCreated struct {
	AppointmentID string
	PatientID     string
	DoctorID      string
	ClinicID      string
	ScheduledAt   time.Time
	Duration      int
	Timestamp     time.Time
}

type AppointmentUpdated struct {
	AppointmentID string
	PatientID     string
	DoctorID      string
	OldTime       time.Time
	NewTime       time.Time
	Timestamp     time.Time
}

type AppointmentCancelled struct {
	AppointmentID string
	PatientID     string
	DoctorID      string
	Reason        string
	CancelledBy   string
	Timestamp     time.Time
}

type AppointmentCompleted struct {
	AppointmentID string
	PatientID     string
	DoctorID      string
	Timestamp     time.Time
}

// Clinical Events

type PrescriptionIssued struct {
	PrescriptionID string
	AppointmentID  string
	PatientID      string
	DoctorID       string
	Medications    []string
	Timestamp      time.Time
}

type LabOrderCreated struct {
	LabOrderID string
	PatientID  string
	DoctorID   string
	TestCodes  []string
	Timestamp  time.Time
}

type LabResultsAvailable struct {
	LabOrderID string
	PatientID  string
	ResultsURL string
	Timestamp  time.Time
}

type EHRUpdated struct {
	PatientID    string
	DoctorID     string
	RecordType   string // "vitals", "diagnosis", "notes"
	RecordID     string
	Timestamp    time.Time
}

// Payment Events

type PaymentInitiated struct {
	PaymentID     string
	PatientID     string
	Amount        float64
	PaymentType   string
	ReferenceID   string
	Timestamp     time.Time
}

type PaymentCompleted struct {
	PaymentID           string
	PatientID           string
	Amount              float64
	GatewayTransactionID string
	Timestamp           time.Time
}

type PaymentFailed struct {
	PaymentID     string
	PatientID     string
	Amount        float64
	Reason        string
	Timestamp     time.Time
}

type RefundIssued struct {
	PaymentID     string
	RefundID      string
	PatientID     string
	Amount        float64
	Reason        string
	Timestamp     time.Time
}

// Notification Events (used internally to trigger notifications)

type SendSMSNotification struct {
	PhoneNumber string
	Message     string
	Priority    string // "high", "medium", "low"
}

type SendEmailNotification struct {
	Email    string
	Subject  string
	Body     string
	Template string
	Data     map[string]interface{}
	Priority string
}

type SendPushNotification struct {
	UserID   string
	Title    string
	Body     string
	Data     map[string]string
	Priority string
}

// Pharmacy Events

type PharmacyOrderCreated struct {
	OrderID        string
	PrescriptionID string
	PatientID      string
	PharmacyID     string
	Medications    []string
	Timestamp      time.Time
}

type PharmacyOrderDelivered struct {
	OrderID    string
	PatientID  string
	Timestamp  time.Time
}

// Emergency Events

type EmergencyAlertRaised struct {
	AlertID     string
	PatientID   string
	Location    string
	Severity    string
	Description string
	Timestamp   time.Time
}

type EmergencyResolved struct {
	AlertID      string
	PatientID    string
	ResolvedBy   string
	Resolution   string
	Timestamp    time.Time
}

// ABDM Events

type ABHALinked struct {
	UserID     string
	ABHANumber string
	Timestamp  time.Time
}

type HealthRecordShared struct {
	PatientID     string
	RecipientID   string
	RecordType    string
	ConsentID     string
	Timestamp     time.Time
}
