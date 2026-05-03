package session_data

type SessionDataRequest struct {
	Keys []string `json:"keys"`
}

type SessionDataResponse = map[string]any
