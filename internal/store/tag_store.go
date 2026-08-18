package store

import (
	"database/sql"

	"fire-equipment-inspection-ledger/internal/model"
)

// TagStore 设施标签仓储：维护设施与标签的多对多关联。
type TagStore struct {
	db *sql.DB
}

func NewTagStore(db *sql.DB) *TagStore {
	return &TagStore{db: db}
}

// EnsureTable 确保标签表存在（由 db 迁移脚本统一建表后调用可省略）。
func (s *TagStore) EnsureTable() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		facility_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (facility_id) REFERENCES facilities(id)
	);`)
	return err
}

// ListByFacility 查询某设施的标签。
func (s *TagStore) ListByFacility(facilityID int64) ([]*model.Tag, error) {
	rows, err := s.db.Query(`SELECT id,facility_id,name,created_at FROM tags WHERE facility_id=? ORDER BY id`, facilityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := []*model.Tag{}
	for rows.Next() {
		t := &model.Tag{}
		if err := rows.Scan(&t.ID, &t.FacilityID, &t.Name, &t.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

// ReplaceForFacility 在事务中删除该设施现有标签并写入新标签集合。
func (s *TagStore) ReplaceForFacility(facilityID int64, names []string, now string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM tags WHERE facility_id=?`, facilityID); err != nil {
		return err
	}
	for _, n := range names {
		if _, err := tx.Exec(`INSERT INTO tags (facility_id,name,created_at) VALUES (?,?,?)`,
			facilityID, n, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
