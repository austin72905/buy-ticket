package domain

import "time"

type OrganizerStatus int8

const (
	OrganizerStatusActive OrganizerStatus = iota + 1
	OrganizerStatusDisabled
)

type Organizer struct {
	ID        int64
	Name      string
	Status    OrganizerStatus
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}
