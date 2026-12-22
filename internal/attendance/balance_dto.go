package attendance

type RegularizationBalance struct {
	Used int `json:"used"`
	Remaining int `json:"remaining"`
}

type BalanceDTO struct {
	TypeA RegularizationBalance `json:"type_a"`
	TypeB RegularizationBalance `json:"type_b"`
}
