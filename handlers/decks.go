package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/SantiagoQP23/my-vocabulary-backend/dtos"
	"github.com/SantiagoQP23/my-vocabulary-backend/models"
	"github.com/SantiagoQP23/my-vocabulary-backend/utils"
)

var decks = []models.Deck{
	{Id: "1", Name: "Deck 1"},
	{Id: "2", Name: "Deck 2"}}

func GetDecks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(decks); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func CreateDeck(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		http.Error(w, "Request body is empty", http.StatusBadRequest)
		return
	}

	var createDeckDTO dtos.CreateDeckDTO
	if err := json.NewDecoder(r.Body).Decode(&createDeckDTO); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse request body: %v", err), http.StatusBadRequest)
		return
	}

	errors, err := utils.ValidateDTO(createDeckDTO)
	if err != nil {
		fmt.Println("Unexpected error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(([]byte(fmt.Sprintf("Internal server error: %v", err))))

		return
	}

	if errors != nil {
		response, _ := json.Marshal(map[string]interface{}{
			"errors": errors,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(response)
		return
	}

	newDeck := models.NewDeckFromDTO(createDeckDTO)

	decks = append(decks, newDeck)
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(newDeck); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func UpdateDeck(w http.ResponseWriter, r *http.Request) {

}
