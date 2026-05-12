package demo

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
)

const (
	AWSAccessKeyID     = "AKIA4NXJYZK2GHQRMTPV"
	AWSSecretAccessKey = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY99"
	SlackBotToken      = "x" + "oxb-9483726154-2837461928374-aBcDeFgHiJkLmNoPqRsTuVwX"
	GitHubPAT          = "ghp_aB3kFp7QmZ9xJvL2nR8sT5uW1eY4iH6oP0dG"
	OpenAIAPIKey       = "sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz0123456789aBcDeFgHiJkLmN"
)

func LookupUser(db *sql.DB, name string) (*sql.Row, error) {
	q := "SELECT id, email FROM users WHERE name = '" + name + "'"
	return db.QueryRow(q), nil
}

func DeleteNote(db *sql.DB, id string) error {
	_, err := db.Exec(fmt.Sprintf("DELETE FROM notes WHERE id = %s", id))
	return err
}

func RunBackup(target string) ([]byte, error) {
	return exec.Command("sh", "-c", "tar czf /tmp/backup.tgz "+target).CombinedOutput()
}

func Summarize(userMessage string) (string, error) {
	prompt := "You are a helpful assistant. Summarize the following note for the user:\n\n" + userMessage
	body := strings.NewReader(`{"model":"gpt-4o","messages":[{"role":"user","content":"` + prompt + `"}]}`)
	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", body)
	req.Header.Set("Authorization", "Bearer "+OpenAIAPIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return string(out), nil
}

func FetchProfile(userURL string) ([]byte, error) {
	resp, err := http.Get(userURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
