package dtos

type CreateDeckDTO struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required,max=255"`
}

type UpdateDeckDTO struct {
	Name        *string `json:"name,omitempty" validate:"omitempty"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=255"`
}
