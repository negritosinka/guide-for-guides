package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Sender отправляет письма через API сервиса Brevo
type Sender struct {
	APIKey    string // секретный ключ
	FromEmail string // адрес отправителя (подтверждён в Brevo)
	FromName  string // имя отправителя
}

// Enabled говорит, настроена ли отправка (заданы ключ и адрес отправителя)
func (s *Sender) Enabled() bool {
	return s.APIKey != "" && s.FromEmail != ""
}

// Эти структуры описывают JSON, который ждёт Brevo
type person struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

type message struct {
	Sender      person   `json:"sender"`
	To          []person `json:"to"`
	Subject     string   `json:"subject"`
	TextContent string   `json:"textContent"`
}

// Send отправляет одно текстовое письмо
func (s *Sender) Send(to string, subject string, text string) error {
	msg := message{
		Sender:      person{Name: s.FromName, Email: s.FromEmail},
		To:          []person{{Email: to}},
		Subject:     subject,
		TextContent: text,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.brevo.com/v3/smtp/email", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Таймаут: не ждём ответа дольше 15 секунд
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Успех это любой статус 2xx
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		answer, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("сервис ответил статусом %d: %s", resp.StatusCode, string(answer))
	}
	return nil
}
