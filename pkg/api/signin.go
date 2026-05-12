package api

import (
	"encoding/json"
	"net/http"
)

type signinRequest struct {
	Password string `json:"password"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "метод запроса не поддерживается")
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать JSON с паролем")
		return
	}

	if password == "" || req.Password != password {
		writeError(w, http.StatusUnauthorized, "неверный пароль")
		return
	}

	token, err := makeToken(password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать токен")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
