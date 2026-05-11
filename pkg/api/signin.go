package api

import (
	"encoding/json"
	"net/http"
	"os"
)

type signinRequest struct {
	Password string `json:"password"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "метод запроса не поддерживается"})
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": "не удалось прочитать JSON с паролем"})
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if password == "" || req.Password != password {
		writeJSON(w, map[string]string{"error": "неверный пароль"})
		return
	}

	token, err := makeToken(password)
	if err != nil {
		writeJSON(w, map[string]string{"error": "не удалось создать токен"})
		return
	}

	writeJSON(w, map[string]string{"token": token})
}
