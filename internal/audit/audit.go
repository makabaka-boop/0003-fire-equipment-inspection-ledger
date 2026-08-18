package audit

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Writer 负责追加式审计日志写入。
type Writer struct {
	db *sql.DB
}

func NewWriter(db *sql.DB) *Writer {
	return &Writer{db: db}
}

// Record 写入一条审计日志。
func (w *Writer) Record(resourceType string, resourceID int64, action, operator, reason string, snapshot any) error {
	var snapBytes []byte
	if snapshot != nil {
		snapBytes, _ = json.Marshal(snapshot)
	} else {
		snapBytes = []byte("{}")
	}
	_, err := w.db.Exec(`INSERT INTO audit_logs
		(resource_type,resource_id,action,operator,reason,snapshot,created_at)
		VALUES (?,?,?,?,?,?,?)`,
		resourceType, resourceID, action, operator, reason, string(snapBytes), time.Now())
	return err
}

// RecordInTx 在既有事务内写入审计日志。
func RecordInTx(tx *sql.Tx, resourceType string, resourceID int64, action, operator, reason string, snapshot any) error {
	var snapBytes []byte
	if snapshot != nil {
		snapBytes, _ = json.Marshal(snapshot)
	} else {
		snapBytes = []byte("{}")
	}
	_, err := tx.Exec(`INSERT INTO audit_logs
		(resource_type,resource_id,action,operator,reason,snapshot,created_at)
		VALUES (?,?,?,?,?,?,?)`,
		resourceType, resourceID, action, operator, reason, string(snapBytes), time.Now())
	return err
}
