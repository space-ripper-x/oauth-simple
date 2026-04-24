package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"

	"golang.org/x/oauth2"
)

type StateStore struct {
	mu sync.Mutex
	store string
}

func NewStateStore() *StateStore {
	return &StateStore{}
}

func (s *StateStore) Get() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store
}

func (s *StateStore) Set(state string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store = state
}

func (s *StateStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store = ""
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

var (
	// Configurações do OAuth2, utilizando variáveis de ambiente com valores padrão para uso de..
	// ..keycloak local. Certifique-se de ajustar as URLs e credenciais conforme necessário para seu ambiente.
	oauthConfig = &oauth2.Config{
		ClientID:     getEnv("OAUTH_CLIENT_ID", "go-client"),
		ClientSecret: getEnv("OAUTH_CLIENT_SECRET", "kIBo1ILLudKWLCB95Xi39VVYzNpei0jH"), 
		RedirectURL:  getEnv("OAUTH_REDIRECT_URL", "http://localhost:3001/callback"),
		Scopes: []string{"openid", "profile", "email"},
		Endpoint: oauth2.Endpoint{ 
			AuthURL:  getEnv("OAUTH_AUTH_URL", "http://localhost:8080/realms/test-realm/protocol/openid-connect/auth"),                
			TokenURL: getEnv("OAUTH_TOKEN_URL", "http://localhost:8080/realms/test-realm/protocol/openid-connect/token"),
		},
	}
	stateStore = NewStateStore()
)

func generateState() (string, error) {
	b := make([]byte, 32)
	if  _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintln(w, "<h1>Oauth</h1> <a href=\"/login\">Welcome to the OAuth2 Client!</a>")
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	state, err := generateState()
	if err != nil {
		http.Error(w, "Failed to generate state", http.StatusInternalServerError)
		return
	}
	stateStore.Set(state)
	http.Redirect(w, r, oauthConfig.AuthCodeURL(state), http.StatusFound)
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	expectedState := stateStore.Get()
	receivedState := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if expectedState == "" || receivedState == "" || expectedState != receivedState {
		http.Error(w, "Invalid state parameter", http.StatusBadRequest)
		return
	}
	if code == "" {
		http.Error(w, "Code not found in query parameters", http.StatusBadRequest)
		return
	}
	token, err := oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, "Failed to exchange code for token: "+err.Error(), http.StatusInternalServerError)
		return
	}
	stateStore.Clear()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"login successful","token_type":"%s","has_access_token":%t}`,
		token.TokenType,
		token.AccessToken != "",
	)
}

func main(){
	port := getEnv("APP_PORT", "3001")
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/callback", handleCallback)
	fmt.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}