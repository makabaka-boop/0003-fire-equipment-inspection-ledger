package service

import (
	"database/sql"
	"time"

	"fire-equipment-inspection-ledger/internal/model"
)

// Reminder 提醒项。
type Reminder struct {
	FacilityID      int64  `json:"facility_id"`
	Code            string `json:"code"`
	Type            string `json:"type"`
	Location        string `json:"location"`
	Kind            string `json:"kind"`
	InspectDueDate  string `json:"inspect_due_date"`
	NextInspectDate string `json:"next_inspect_date"`
	Days            int    `json:"days"`
}

// ReminderService 临期/逾期提醒生成。
type ReminderService struct {
	db *sql.DB
}

func NewReminderService(db *sql.DB) *ReminderService {
	return &ReminderService{db: db}
}

// List 返回临期与逾期提醒。
func (s *ReminderService) List() ([]Reminder, error) {
	today := time.Now().Format(model.DateLayout)
	soon := time.Now().AddDate(0, 0, 30).Format(model.DateLayout)
	rows, err := s.db.Query(`SELECT id,code,type,location,inspect_due_date,next_inspect_date
		FROM facilities WHERE deleted_at IS NULL AND (inspect_due_date<=? OR next_inspect_date<=? OR next_inspect_date='')
		ORDER BY inspect_due_date`, soon, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reminders := []Reminder{}
	for rows.Next() {
		var r Reminder
		if err := rows.Scan(&r.FacilityID, &r.Code, &r.Type, &r.Location, &r.InspectDueDate, &r.NextInspectDate); err != nil {
			return nil, err
		}
		due, err := time.Parse(model.DateLayout, r.InspectDueDate)
		if err != nil {
			continue
		}
		days := int(due.Sub(time.Now()).Hours() / 24)
		r.Days = days
		if r.InspectDueDate < today {
			r.Kind = "逾期"
		} else {
			r.Kind = "临期"
		}
		reminders = append(reminders, r)
	}
	return reminders, nil
}
