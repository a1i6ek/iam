package fields

const targetType = "user_field"

type rulesRequest struct {
	Label      string   `json:"label" validate:"max=100"`
	IsRequired bool     `json:"is_required"`
	IsUnique   bool     `json:"is_unique"`
	Min        *float64 `json:"min"`
	Max        *float64 `json:"max"`
	StartsWith string   `json:"starts_with" validate:"max=64"`
}

type fieldRequest struct {
	rulesRequest

	Name string `json:"name" validate:"required,column"`
	Type string `json:"type" validate:"required,fieldtype"`
}
