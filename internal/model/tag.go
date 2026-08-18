package model

// Tag 设施标签，支持备注式多标签关联。
type Tag struct {
	ID         int64  `json:"id"`
	FacilityID int64  `json:"facility_id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"created_at"`
}
