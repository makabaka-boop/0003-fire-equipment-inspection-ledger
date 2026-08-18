package model

import (
	"strings"
	"testing"
)

func TestFacilityInputValidate(t *testing.T) {
	base := FacilityInput{
		Code: "F-1", Type: "灭火器", Location: "大堂", Status: "正常",
		InstallDate: "2023-01-01", InspectDueDate: "2024-01-01",
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
	bad := base
	bad.InspectDueDate = "2022-01-01"
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "不得早于安装日期") {
		t.Fatalf("expected due-before-install error, got %v", err)
	}
	missing := base
	missing.Code = ""
	if err := missing.Validate(); err == nil {
		t.Fatal("expected empty code error")
	}
}

func TestInspectionValidateDateNotFuture(t *testing.T) {
	in := InspectionInput{FacilityID: 1, Inspector: "张三", InspectDate: "2999-01-01", Conclusion: "正常"}
	if err := in.Validate(); err == nil || !strings.Contains(err.Error(), "不得晚于当天") {
		t.Fatalf("expected future-date error, got %v", err)
	}
}

func TestRectificationDeadlineNotPast(t *testing.T) {
	in := RectificationInput{InspectionID: 1, Issue: "问题", Deadline: "2000-01-01", Assignee: "李四"}
	if err := in.Validate(); err == nil || !strings.Contains(err.Error(), "不得早于当天") {
		t.Fatalf("expected past-deadline error, got %v", err)
	}
}

func TestRecheckRequiresConclusion(t *testing.T) {
	in := RecheckInput{RecheckDate: "2024-01-01", RecheckBy: "王五"}
	if err := in.Validate(); err == nil || !strings.Contains(err.Error(), "复检必须填写结论") {
		t.Fatalf("expected missing conclusion error, got %v", err)
	}
}
