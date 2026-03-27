package model

import "time"

type OperationLog struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	OperatorID     uint      `gorm:"column:operator_id;not null;index" json:"operator_id"`
	OperatorName   string    `gorm:"column:operator_name;size:100;not null;default:'';index" json:"operator_name"`
	Module         string    `gorm:"column:module;size:100;not null;default:'';index" json:"module"`
	ResourceType   string    `gorm:"column:resource_type;size:100;not null;default:'';index" json:"resource_type"`
	ResourceID     string    `gorm:"column:resource_id;size:128;not null;default:'';index" json:"resource_id"`
	ResourceName   string    `gorm:"column:resource_name;size:255;not null;default:''" json:"resource_name"`
	Action         string    `gorm:"column:action;size:100;not null;default:'';index" json:"action"`
	Method         string    `gorm:"column:method;size:16;not null;default:'';index" json:"method"`
	Path           string    `gorm:"column:path;size:255;not null;default:'';index" json:"path"`
	ClientIP       string    `gorm:"column:client_ip;size:64;not null;default:''" json:"client_ip"`
	UserAgent      string    `gorm:"column:user_agent;size:512;not null;default:''" json:"user_agent"`
	RequestSummary string    `gorm:"column:request_summary;type:text" json:"request_summary"`
	BeforeSnapshot string    `gorm:"column:before_snapshot;type:longtext" json:"before_snapshot"`
	AfterSnapshot  string    `gorm:"column:after_snapshot;type:longtext" json:"after_snapshot"`
	ChangeDiff     string    `gorm:"column:change_diff;type:longtext" json:"change_diff"`
	ResultSummary  string    `gorm:"column:result_summary;type:text" json:"result_summary"`
	StatusCode     int       `gorm:"column:status_code;not null;default:0;index" json:"status_code"`
	Success        bool      `gorm:"column:success;not null;default:false;index" json:"success"`
	TraceID        string    `gorm:"column:trace_id;size:128;not null;default:'';index" json:"trace_id"`
	Signature      string    `gorm:"column:signature;size:128;not null;default:'';index" json:"signature"`
	OccurredAt     time.Time `gorm:"column:occurred_at;not null;index" json:"occurred_at"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

func (OperationLog) TableName() string {
	return "operation_logs"
}
