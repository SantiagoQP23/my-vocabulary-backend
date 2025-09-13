package models

import "github.com/SantiagoQP23/my-vocabulary-backend/dtos"

type Deck struct {
	Id          string `json:"id"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required,max=255"`
}

func NewDeckFromDTO(dto dtos.CreateDeckDTO) Deck {
	return Deck{
		Id:          "1",
		Name:        dto.Name,
		Description: dto.Description,
	}
}
