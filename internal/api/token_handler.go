package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gcavanunez/fem-go-project/internal/store"
	"github.com/gcavanunez/fem-go-project/internal/tokens"
	"github.com/gcavanunez/fem-go-project/internal/utils"
)

type TokenHandler struct {
	tokenStore store.TokenStore
	userStore  store.UserStore
	logger     *log.Logger
}

type createTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewTokenHandler(tokenStore store.TokenStore, userStore store.UserStore, logger *log.Logger) *TokenHandler {
	return &TokenHandler{
		tokenStore: tokenStore,
		userStore:  userStore,
		logger:     logger,
	}
}

func (h *TokenHandler) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	var req createTokenRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("ERROR: createTokenRequest: %v", err)
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid request payload"})
		return
	}
	user, err := h.userStore.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		h.logger.Printf("ERROR: getUserByUsername: %v", err)
		utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid username or password"})
		return
	}
	passwordValid, err := user.PasswordHash.Compare(req.Password)
	if err != nil || !passwordValid {
		h.logger.Printf("ERROR: comparePassword: %v", err)
		utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid username or password"})
		return
	}

	token, err := h.tokenStore.CreateNewToken(user.ID, 24*time.Hour, tokens.ScopeAuth)
	if err != nil {
		h.logger.Printf("ERROR: createNewToken: %v", err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJson(w, http.StatusCreated, utils.Envelope{"token": token})
}
