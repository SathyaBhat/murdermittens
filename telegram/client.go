package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	token   string
	baseURL string
	client  *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:   token,
		baseURL: "https://api.telegram.org/bot" + token,
		client:  &http.Client{},
	}
}

type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

type Message struct {
	MessageID         int64              `json:"message_id"`
	Chat              Chat               `json:"chat"`
	Text              string             `json:"text"`
	From              *User              `json:"from"`
	MessageThreadID   int64              `json:"message_thread_id,omitempty"`
	ForumTopicCreated *ForumTopicCreated `json:"forum_topic_created,omitempty"`
	ReplyToMessage    *ReplyToMessage    `json:"reply_to_message,omitempty"`
}

type ReplyToMessage struct {
	MessageID         int64              `json:"message_id"`
	Chat              Chat               `json:"chat"`
	Date              int                `json:"date"`
	MessageThreadID   int64              `json:"message_thread_id"`
	ForumTopicCreated *ForumTopicCreated `json:"forum_topic_created,omitempty"`
	IsTopicMessage    bool               `json:"is_topic_message"`
}

type ForumTopicCreated struct {
	Name      string `json:"name"`
	IconColor int    `json:"icon_color"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

type SendMessageRequest struct {
	ChatID           int64  `json:"chat_id"`
	Text             string `json:"text"`
	ReplyToMessageID int64  `json:"reply_to_message_id,omitempty"`
	ParseMode        string `json:"parse_mode,omitempty"`
}

type GetUpdatesResponse struct {
	OK     bool     `json:"ok"`
	Result []Update `json:"result"`
}

type SendMessageResponse struct {
	OK     bool    `json:"ok"`
	Result Message `json:"result"`
}

func (c *Client) GetUpdates(offset int64) ([]Update, error) {
	url := c.baseURL + "/getUpdates"
	var reqBody io.Reader
	if offset > 0 {
		reqBody = bytes.NewBufferString(fmt.Sprintf(`{"offset": %d, "timeout": 30}`, offset))
	} else {
		reqBody = bytes.NewBufferString(`{"timeout": 30}`)
	}

	req, err := http.NewRequest("POST", url, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result GetUpdatesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if !result.OK {
		return nil, fmt.Errorf("telegram API error: %s", body)
	}

	return result.Result, nil
}

func (c *Client) SendMessage(chatID int64, text string, replyToMessageID int64) error {
	url := c.baseURL + "/sendMessage"

	req := SendMessageRequest{
		ChatID:           chatID,
		Text:             text,
		ReplyToMessageID: replyToMessageID,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := c.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error: %s", respBody)
	}

	return nil
}

func (c *Client) GetMe() (string, error) {
	url := c.baseURL + "/getMe"

	resp, err := c.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			Username string `json:"username"`
		} `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if !result.OK {
		return "", fmt.Errorf("telegram API error: %s", body)
	}

	return result.Result.Username, nil
}

func (c *Client) GetForumTopic(chatID int64, messageThreadID int64) (string, error) {
	url := c.baseURL + "/getForumTopic"

	req := struct {
		ChatID          int64 `json:"chat_id"`
		MessageThreadID int64 `json:"message_thread_id"`
	}{
		ChatID:          chatID,
		MessageThreadID: messageThreadID,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	resp, err := c.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			Name string `json:"name"`
		} `json:"result"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", err
	}

	if !result.OK {
		return "", fmt.Errorf("telegram API error: %s", respBody)
	}

	return result.Result.Name, nil
}

func init() {
	os.Setenv("TZ", "UTC")
}
