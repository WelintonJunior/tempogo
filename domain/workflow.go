package domain

type Workflow struct {
	ID int64 `json:"id" gorm:"primaryKey;autoIncrement"`

	Events []Event `json:"events,omitempty" gorm:"foreignKey:WorkflowID;references:ID"`
}
