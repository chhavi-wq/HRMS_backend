package leave

type balanceDTO struct {
	LeaveTypeID string `json:"leave_type_id"`
	LeaveTypeName string `json:"leave_type_name"`
	Year int `json:"year"`
	TotalAllocated float64 	`json:"total_allocated"`
	Used float64 `json:"used"`
	Remaining float64 `json:"remaining"`
	CarriedForward float64 `json:"carried_forward"`
}