package model

import (
	"errors"
	"time"
)

// 时间格式，全服务统一使用。
const DateLayout = "2006-01-02"

// 状态与结论常量。
const (
	FacilityStatusNormal    = "正常"
	FacilityStatusDisabled  = "停用"
	FacilityStatusRepairing = "维修中"
	FacilityStatusScrap     = "待报废"

	ConclusionNormal = "正常"
	ConclusionIssue  = "异常"

	RectStatusPending    = "待整改"
	RectStatusOngoing    = "整改中"
	RectStatusRechecking = "待复检"
	RectStatusClosed     = "已闭环"

	RecheckPass = "合格"
	RecheckFail = "不合格"
)

// RectificationStatusAfterRecheck returns the state that follows a recheck.
// A failed recheck deliberately reopens the work item so it can enter the
// normal pending/ongoing/complete cycle again.
func RectificationStatusAfterRecheck(conclusion string) (string, error) {
	switch conclusion {
	case RecheckPass:
		return RectStatusClosed, nil
	case RecheckFail:
		return RectStatusPending, nil
	default:
		return "", ErrValidation
	}
}

// IsRectificationWorkStatus reports whether a rectification can still be
// worked on. Keeping this predicate next to the status constants prevents
// callers from accidentally treating a failed recheck as terminal.
func IsRectificationWorkStatus(status string) bool {
	return status == RectStatusPending || status == RectStatusOngoing
}

// IsRectificationRecheckStatus reports whether a rectification is awaiting a
// recheck decision.
func IsRectificationRecheckStatus(status string) bool {
	return status == RectStatusRechecking
}

// 通用校验错误，供服务层映射到统一错误码。
var (
	ErrNotFound   = errors.New("资源不存在")
	ErrConflict   = errors.New("唯一冲突")
	ErrState      = errors.New("状态冲突")
	ErrRule       = errors.New("业务规则失败")
	ErrValidation = errors.New("参数校验失败")
	ErrInternal   = errors.New("内部错误")
)

// Facility 消防设施。
type Facility struct {
	ID              int64      `json:"id"`
	Code            string     `json:"code"`
	Type            string     `json:"type"`
	Location        string     `json:"location"`
	Status          string     `json:"status"`
	InstallDate     string     `json:"install_date"`
	InspectDueDate  string     `json:"inspect_due_date"`
	LastInspectDate string     `json:"last_inspect_date"`
	NextInspectDate string     `json:"next_inspect_date"`
	Note            string     `json:"note"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

// FacilityInput 创建/更新设施时的输入。
type FacilityInput struct {
	Code            string `json:"code"`
	Type            string `json:"type"`
	Location        string `json:"location"`
	Status          string `json:"status"`
	InstallDate     string `json:"install_date"`
	InspectDueDate  string `json:"inspect_due_date"`
	LastInspectDate string `json:"last_inspect_date"`
	NextInspectDate string `json:"next_inspect_date"`
	Note            string `json:"note"`
}

// Inspection 巡检记录。
type Inspection struct {
	ID          int64     `json:"id"`
	FacilityID  int64     `json:"facility_id"`
	Inspector   string    `json:"inspector"`
	InspectDate string    `json:"inspect_date"`
	Conclusion  string    `json:"conclusion"`
	Finding     string    `json:"finding"`
	CreatedAt   time.Time `json:"created_at"`
}

type InspectionInput struct {
	FacilityID  int64  `json:"facility_id"`
	Inspector   string `json:"inspector"`
	InspectDate string `json:"inspect_date"`
	Conclusion  string `json:"conclusion"`
	Finding     string `json:"finding"`
}

// Rectification 整改单。
type Rectification struct {
	ID                int64     `json:"id"`
	InspectionID      int64     `json:"inspection_id"`
	FacilityID        int64     `json:"facility_id"`
	Issue             string    `json:"issue"`
	Deadline          string    `json:"deadline"`
	Assignee          string    `json:"assignee"`
	Status            string    `json:"status"`
	CompleteDate      string    `json:"complete_date"`
	CompleteNote      string    `json:"complete_note"`
	RecheckDate       string    `json:"recheck_date"`
	RecheckBy         string    `json:"recheck_by"`
	RecheckConclusion string    `json:"recheck_conclusion"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type RectificationInput struct {
	InspectionID int64  `json:"inspection_id"`
	Issue        string `json:"issue"`
	Deadline     string `json:"deadline"`
	Assignee     string `json:"assignee"`
}

type RectifyInput struct {
	CompleteDate string `json:"complete_date"`
	CompleteNote string `json:"complete_note"`
}

type RecheckInput struct {
	RecheckDate       string `json:"recheck_date"`
	RecheckBy         string `json:"recheck_by"`
	RecheckConclusion string `json:"recheck_conclusion"`
}

// AuditLog 操作日志（追加式）。
type AuditLog struct {
	ID           int64     `json:"id"`
	ResourceType string    `json:"resource_type"`
	ResourceID   int64     `json:"resource_id"`
	Action       string    `json:"action"`
	Operator     string    `json:"operator"`
	Reason       string    `json:"reason"`
	Snapshot     string    `json:"snapshot"`
	CreatedAt    time.Time `json:"created_at"`
}

// ValidateDate 校验日期字符串格式（供服务层复用）。
func ValidateDate(s, field string) error {
	return validateDate(s, field)
}

// validateDate 校验日期字符串格式。
func validateDate(s, field string) error {
	if s == "" {
		return nil
	}
	_, err := time.Parse(DateLayout, s)
	if err != nil {
		return errors.New(field + " 格式应为 YYYY-MM-DD")
	}
	return nil
}

// Validate 设施输入校验：唯一编号（由仓储保证）、非空必填、日期关系。
func (in FacilityInput) Validate() error {
	if in.Code == "" {
		return errors.New("编号不能为空")
	}
	if in.Type == "" {
		return errors.New("类型不能为空")
	}
	if in.Location == "" {
		return errors.New("位置不能为空")
	}
	if in.Status == "" {
		return errors.New("状态不能为空")
	}
	if in.InstallDate == "" {
		return errors.New("安装日期不能为空")
	}
	if in.InspectDueDate == "" {
		return errors.New("检定到期日不能为空")
	}
	if err := validateDate(in.InstallDate, "安装日期"); err != nil {
		return err
	}
	if err := validateDate(in.InspectDueDate, "检定到期日"); err != nil {
		return err
	}
	if err := validateDate(in.LastInspectDate, "最近巡检日"); err != nil {
		return err
	}
	if err := validateDate(in.NextInspectDate, "下次巡检日"); err != nil {
		return err
	}
	install, _ := time.Parse(DateLayout, in.InstallDate)
	due, _ := time.Parse(DateLayout, in.InspectDueDate)
	if due.Before(install) {
		return errors.New("检定到期日不得早于安装日期")
	}
	return nil
}

// StatusAllowed 校验设施状态取值。
func (in FacilityInput) ValidateStatus() error {
	switch in.Status {
	case FacilityStatusNormal, FacilityStatusDisabled, FacilityStatusRepairing, FacilityStatusScrap:
		return nil
	}
	return errors.New("非法设施状态")
}

// Validate 巡检输入：日期不得晚于当天、结论取值。
func (in InspectionInput) Validate() error {
	if in.FacilityID <= 0 {
		return errors.New("设施 ID 不能为空")
	}
	if in.Inspector == "" {
		return errors.New("巡检人不能为空")
	}
	if in.InspectDate == "" {
		return errors.New("巡检日期不能为空")
	}
	if err := validateDate(in.InspectDate, "巡检日期"); err != nil {
		return err
	}
	if in.Conclusion != ConclusionNormal && in.Conclusion != ConclusionIssue {
		return errors.New("结论必须为正常或异常")
	}
	today := time.Now().Format(DateLayout)
	if in.InspectDate > today {
		return errors.New("巡检日期不得晚于当天")
	}
	return nil
}

// Validate 整改单创建输入：限期不得早于当天。
func (in RectificationInput) Validate() error {
	if in.InspectionID <= 0 {
		return errors.New("来源巡检 ID 不能为空")
	}
	if in.Issue == "" {
		return errors.New("问题描述不能为空")
	}
	if in.Deadline == "" {
		return errors.New("整改限期不能为空")
	}
	if err := validateDate(in.Deadline, "整改限期"); err != nil {
		return err
	}
	if in.Assignee == "" {
		return errors.New("责任人不能为空")
	}
	today := time.Now().Format(DateLayout)
	if in.Deadline < today {
		return errors.New("整改限期不得早于当天")
	}
	return nil
}

// Validate 复检输入：结论必填。
func (in RecheckInput) Validate() error {
	if in.RecheckDate == "" {
		return errors.New("复检日期不能为空")
	}
	if err := validateDate(in.RecheckDate, "复检日期"); err != nil {
		return err
	}
	if in.RecheckBy == "" {
		return errors.New("复检人不能为空")
	}
	if in.RecheckConclusion != RecheckPass && in.RecheckConclusion != RecheckFail {
		return errors.New("复检必须填写结论（合格/不合格）")
	}
	return nil
}
