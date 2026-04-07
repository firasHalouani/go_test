package main

import (
	"fmt"
	"net/http"
	"os/exec"
)

func commandInjection(w http.ResponseWriter, r *http.Request) {
	cmd := r.URL.Query().Get("cmd")

	// ❌ Command Injection
	out, err := exec.Command("sh", "-c", cmd).Output()

	if err != nil {
		fmt.Fprintf(w, "Error: %s", err)
		return
	}

	fmt.Fprintf(w, string(out))
}

func sqlInjection(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")

	// ❌ Simulation SQL Injection (dangerous pattern)
	query := "SELECT * FROM users WHERE name = '" + user + "'"
	fmt.Fprintf(w, "Executing query: %s", query)
}

func hardcodedSecret() {
	// ❌ Secret en dur
	apiKey := "12345-SECRET-KEY"
	fmt.Println("API Key:", apiKey)
}

func weakCrypto() {
	// ❌ Mauvaise pratique (hash faible simulé)
	password := "admin123"
	fmt.Println("Hashed password:", password) // pas hashé réellement
}

func main() {
	http.HandleFunc("/cmd", commandInjection)
	http.HandleFunc("/sql", sqlInjection)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)

	hardcodedSecret()
	weakCrypto()
}
