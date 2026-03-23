package opencode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ---------------------------------------------------------------------------
// Event type constants (for switch in event loops)
// ---------------------------------------------------------------------------

const (
	EventTypeServerConnected         = "server.connected"
	EventTypeGlobalDisposed          = "global.disposed"
	EventTypePermissionAsked         = "permission.asked"
	EventTypePermissionReplied       = "permission.replied"
	EventTypeQuestionAsked           = "question.asked"
	EventTypeQuestionReplied         = "question.replied"
	EventTypeQuestionRejected        = "question.rejected"
	EventTypeSessionIdle             = "session.idle"
	EventTypeSessionStatus           = "session.status"
	EventTypeSessionCreated          = "session.created"
	EventTypeSessionUpdated          = "session.updated"
	EventTypeSessionDeleted          = "session.deleted"
	EventTypeSessionError            = "session.error"
	EventTypeSessionDiff             = "session.diff"
	EventTypeSessionCompacted        = "session.compacted"
	EventTypeMessageUpdated          = "message.updated"
	EventTypeMessageRemoved          = "message.removed"
	EventTypeMessagePartUpdated      = "message.part.updated"
	EventTypeMessagePartDelta        = "message.part.delta"
	EventTypeMessagePartRemoved      = "message.part.removed"
	EventTypeFileEdited              = "file.edited"
	EventTypeTodoUpdated             = "todo.updated"
	EventTypeInstallationUpdated     = "installation.updated"
	EventTypeInstallationUpdateAvail = "installation.update-available"
	EventTypeProjectUpdated          = "project.updated"
	EventTypeLSPClientDiagnostics    = "lsp.client.diagnostics"
	EventTypeFileWatcherUpdated      = "file.watcher.updated"
	EventTypeCommandExecuted         = "command.executed"
)

// ---------------------------------------------------------------------------
// Event helpers
// ---------------------------------------------------------------------------

// EventType extracts the "type" field from an Event union without full deserialization.
func EventType(e Event) string {
	raw, err := e.MarshalJSON()
	if err != nil {
		return ""
	}
	var envelope struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(raw, &envelope)
	return envelope.Type
}

// EventAs unmarshals an Event's full JSON into a typed event struct (e.g. EventSessionIdle).
func EventAs[T any](e Event) (*T, error) {
	raw, err := e.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// ---------------------------------------------------------------------------
// Auth
// ---------------------------------------------------------------------------

// WithBasicAuth returns a ClientOption that adds HTTP Basic Auth.
func WithBasicAuth(password string) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.SetBasicAuth("opencode", password)
		return nil
	})
}

// ---------------------------------------------------------------------------
// SSE subscription
// ---------------------------------------------------------------------------

// SubscribeEvents opens the global SSE event stream.
func SubscribeEvents(ctx context.Context, client *Client, reqEditors ...RequestEditorFn) (*Stream[GlobalEvent], error) {
	resp, err := client.GlobalEvent(ctx, reqEditors...)
	if err != nil {
		return nil, fmt.Errorf("subscribe events: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("subscribe events: HTTP %d: %s", resp.StatusCode, body)
	}
	return NewSSEStream[GlobalEvent](resp, nil), nil
}

// SubscribeInstanceEvents opens the per-instance SSE event stream.
func SubscribeInstanceEvents(ctx context.Context, client *Client, params *EventSubscribeParams, reqEditors ...RequestEditorFn) (*Stream[Event], error) {
	resp, err := client.EventSubscribe(ctx, params, reqEditors...)
	if err != nil {
		return nil, fmt.Errorf("subscribe instance events: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("subscribe instance events: HTTP %d: %s", resp.StatusCode, body)
	}
	return NewSSEStream[Event](resp, nil), nil
}

// ---------------------------------------------------------------------------
// Union marshal fix — oapi-codegen doesn't generate MarshalJSON for these
// ---------------------------------------------------------------------------

func (t SessionPromptJSONBody_Parts_Item) MarshalJSON() ([]byte, error) {
	return json.RawMessage(t.union).MarshalJSON()
}

func (t *SessionPromptJSONBody_Parts_Item) UnmarshalJSON(b []byte) error {
	t.union = make(json.RawMessage, len(b))
	copy(t.union, b)
	return nil
}

func (t SessionPromptAsyncJSONBody_Parts_Item) MarshalJSON() ([]byte, error) {
	return json.RawMessage(t.union).MarshalJSON()
}

func (t *SessionPromptAsyncJSONBody_Parts_Item) UnmarshalJSON(b []byte) error {
	t.union = make(json.RawMessage, len(b))
	copy(t.union, b)
	return nil
}

// ---------------------------------------------------------------------------
// Prompt body builders
// ---------------------------------------------------------------------------

// textPart is the JSON shape for a text part input.
type textPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// MakeTextPartItem creates a SessionPromptJSONBody_Parts_Item containing a text part.
func MakeTextPartItem(text string) SessionPromptJSONBody_Parts_Item {
	raw, _ := json.Marshal(textPart{Type: "text", Text: text})
	return SessionPromptJSONBody_Parts_Item{union: raw}
}

// MakeTextPartItemAsync creates a SessionPromptAsyncJSONBody_Parts_Item containing a text part.
func MakeTextPartItemAsync(text string) SessionPromptAsyncJSONBody_Parts_Item {
	raw, _ := json.Marshal(textPart{Type: "text", Text: text})
	return SessionPromptAsyncJSONBody_Parts_Item{union: raw}
}

// TextPromptBody creates a prompt request body with a single text part.
func TextPromptBody(text string) SessionPromptJSONRequestBody {
	return SessionPromptJSONRequestBody{
		Parts: []SessionPromptJSONBody_Parts_Item{MakeTextPartItem(text)},
	}
}

// TextPromptAsyncBody creates an async prompt body with a single text part.
func TextPromptAsyncBody(text string) SessionPromptAsyncJSONRequestBody {
	return SessionPromptAsyncJSONRequestBody{
		Parts: []SessionPromptAsyncJSONBody_Parts_Item{MakeTextPartItemAsync(text)},
	}
}

// Ptr is a helper to get a pointer to a value (useful for optional fields).
func Ptr[T any](v T) *T { return &v }
