package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
)

// Open 打开 SQLite 数据库，开启外键与 WAL，并执行建表与种子。
func Open(path string, logger *slog.Logger) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		return nil, err
	}
	if err := Migrate(conn); err != nil {
		return nil, err
	}
	if err := seedIfEmpty(conn, logger); err != nil {
		return nil, err
	}
	return conn, nil
}

// Migrate 建表，供启动与测试复用。
func Migrate(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS facilities (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL UNIQUE,
	type TEXT NOT NULL,
	location TEXT NOT NULL,
	status TEXT NOT NULL,
	install_date TEXT NOT NULL,
	inspect_due_date TEXT NOT NULL,
	last_inspect_date TEXT NOT NULL DEFAULT '',
	next_inspect_date TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL,
	deleted_at DATETIME
);
CREATE TABLE IF NOT EXISTS inspections (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	facility_id INTEGER NOT NULL,
	inspector TEXT NOT NULL,
	inspect_date TEXT NOT NULL,
	conclusion TEXT NOT NULL,
	finding TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL,
	FOREIGN KEY (facility_id) REFERENCES facilities(id)
);
CREATE TABLE IF NOT EXISTS rectifications (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	inspection_id INTEGER NOT NULL UNIQUE,
	facility_id INTEGER NOT NULL,
	issue TEXT NOT NULL,
	deadline TEXT NOT NULL,
	assignee TEXT NOT NULL,
	status TEXT NOT NULL,
	complete_date TEXT NOT NULL DEFAULT '',
	complete_note TEXT NOT NULL DEFAULT '',
	recheck_date TEXT NOT NULL DEFAULT '',
	recheck_by TEXT NOT NULL DEFAULT '',
	recheck_conclusion TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL,
	FOREIGN KEY (inspection_id) REFERENCES inspections(id),
	FOREIGN KEY (facility_id) REFERENCES facilities(id)
);
CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	resource_type TEXT NOT NULL,
	resource_id INTEGER NOT NULL,
	action TEXT NOT NULL,
	operator TEXT NOT NULL,
	reason TEXT NOT NULL,
	snapshot TEXT NOT NULL,
	created_at DATETIME NOT NULL
);
`
	_, err := db.Exec(schema)
	if err != nil {
		return err
	}
	// Repair rows written by the old recheck bug. Without this backfill those
	// items would remain terminal and could not re-enter the rectify workflow.
	_, err = db.Exec(`UPDATE rectifications
		SET status=?, updated_at=?
		WHERE status=? AND recheck_conclusion=?`,
		"待整改", time.Now(), "已闭环", "不合格")
	return err
}

func seedIfEmpty(db *sql.DB, logger *slog.Logger) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM facilities").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if err := Seed(db); err != nil {
		return err
	}
	logger.Info("seed data inserted")
	return nil
}

// Seed 写入种子数据，供启动与测试复用。
func Seed(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	date := now.Format("2006-01-02")
	dueSoon := now.AddDate(0, 0, 10).Format("2006-01-02")
	dueLate := now.AddDate(0, 6, 0).Format("2006-01-02")
	duePast := now.AddDate(0, 0, -5).Format("2006-01-02")

	type fac struct {
		code, typ, loc, status, install, due string
	}
	facs := []fac{
		{"F-001", "灭火器", "1号楼大堂", "正常", "2023-01-10", dueSoon},
		{"F-002", "消火栓", "地下车库A区", "维修中", "2022-06-01", dueLate},
		{"F-003", "烟感", "2号楼走廊", "正常", "2023-03-15", duePast},
		{"F-004", "应急灯", "3号楼楼梯间", "停用", "2021-11-20", dueLate},
		{"F-005", "喷淋", "水泵房", "正常", "2022-09-05", dueSoon},
	}
	facIDs := make([]int64, len(facs))
	for i, f := range facs {
		res, err := tx.Exec(`INSERT INTO facilities
			(code,type,location,status,install_date,inspect_due_date,last_inspect_date,next_inspect_date,note,created_at,updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			f.code, f.typ, f.loc, f.status, f.install, f.due, "", "", "", now, now)
		if err != nil {
			return err
		}
		facIDs[i], _ = res.LastInsertId()
	}

	// 5 条缺陷类数据：异常巡检2条 + 对应整改单（1待复检、2已闭环）
	insRes, err := tx.Exec(`INSERT INTO inspections
		(facility_id,inspector,inspect_date,conclusion,finding,created_at)
		VALUES (?,?,?,?,?,?)`, facIDs[1], "张安保", date, "异常", "压力表读数异常", now)
	if err != nil {
		return err
	}
	ins1, _ := insRes.LastInsertId()
	insRes2, err := tx.Exec(`INSERT INTO inspections
		(facility_id,inspector,inspect_date,conclusion,finding,created_at)
		VALUES (?,?,?,?,?,?)`, facIDs[2], "李安保", date, "异常", "烟感报警器故障", now)
	if err != nil {
		return err
	}
	ins2, _ := insRes2.LastInsertId()

	// 待复检
	_, err = tx.Exec(`INSERT INTO rectifications
		(inspection_id,facility_id,issue,deadline,assignee,status,complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ins1, facIDs[1], "更换压力表", date, "王维修", "待复检", date, "已完成更换", "", "", "", now, now)
	if err != nil {
		return err
	}
	// 已闭环
	_, err = tx.Exec(`INSERT INTO rectifications
		(inspection_id,facility_id,issue,deadline,assignee,status,complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ins2, facIDs[2], "更换烟感报警器", date, "赵维修", "已闭环", date, "已更换新设备", date, "消防管理员", "合格", now, now)
	if err != nil {
		return err
	}

	return tx.Commit()
}
