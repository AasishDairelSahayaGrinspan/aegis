// Package domain defines Aegis's core entities — the shared vocabulary used by
// the AI, memory, conversation, and agent layers.
//
// These types are deliberately free of behavior and of any third-party
// dependency beyond google/uuid and the standard library. They form the
// innermost ring of the architecture: everything may depend on domain; domain
// depends on nothing internal.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role identifies who produced a message in a conversation. The values match
// the conventions used by chat-style LLM APIs.
type Role string

const (
	// RoleSystem carries instructions that shape the assistant's behavior.
	RoleSystem Role = "system"
	// RoleUser is a message authored by the human operator.
	RoleUser Role = "user"
	// RoleAssistant is a message authored by Aegis.
	RoleAssistant Role = "assistant"
	// RoleTool carries the result of a tool invocation back to the model.
	RoleTool Role = "tool"
)

// Valid reports whether r is a recognized role.
func (r Role) Valid() bool {
	switch r {
	case RoleSystem, RoleUser, RoleAssistant, RoleTool:
		return true
	default:
		return false
	}
}

// Message is a single turn in a conversation. ToolCalls is populated on
// assistant messages that request tool execution; ToolCallID links a tool
// result message back to the call that produced it.
type Message struct {
	ID        string     `json:"id"`
	Role      Role       `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string    `json:"tool_call_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	// Meta carries optional provider-specific or diagnostic annotations
	// (token counts, model name, latency) without polluting the core fields.
	Meta map[string]string `json:"meta,omitempty"`
}

// NewMessage constructs a Message with a fresh ID and creation timestamp.
func NewMessage(role Role, content string) Message {
	return Message{
		ID:        uuid.NewString(),
		Role:      role,
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}
}

// ToolCall represents the model's request to invoke a named tool with the given
// JSON-encoded arguments.
type ToolCall struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Arguments is the raw JSON arguments object as produced by the model.
	Arguments string `json:"arguments"`
}

// Conversation is an ordered sequence of messages with identifying metadata.
type Conversation struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewConversation constructs an empty Conversation with a fresh ID.
func NewConversation(title string) *Conversation {
	now := time.Now().UTC()
	return &Conversation{
		ID:        uuid.NewString(),
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Append adds a message to the conversation and advances UpdatedAt.
func (c *Conversation) Append(m Message) {
	c.Messages = append(c.Messages, m)
	c.UpdatedAt = time.Now().UTC()
}

// MemoryKind classifies a stored memory so retrieval can filter by category.
type MemoryKind string

const (
	MemoryProject    MemoryKind = "project"
	MemoryGoal       MemoryKind = "goal"
	MemoryPreference MemoryKind = "preference"
	MemorySkill      MemoryKind = "skill"      // languages, frameworks, tools
	MemoryFact       MemoryKind = "fact"       // general durable fact about the user
	MemoryTask       MemoryKind = "task"       // completed or tracked task
	MemoryRepo       MemoryKind = "repo"       // a GitHub or local repository
	MemoryInterest   MemoryKind = "interest"
)

// MemoryItem is a single durable piece of knowledge about the user or their
// world. Embedding holds the optional vector used for semantic recall; it is
// empty until an embeddings model has processed the item.
type MemoryItem struct {
	ID        string            `json:"id"`
	Kind      MemoryKind        `json:"kind"`
	Content   string            `json:"content"`
	Tags      []string          `json:"tags,omitempty"`
	Embedding []float32         `json:"-"`
	Meta      map[string]string `json:"meta,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// NewMemoryItem constructs a MemoryItem with a fresh ID and timestamps.
func NewMemoryItem(kind MemoryKind, content string) MemoryItem {
	now := time.Now().UTC()
	return MemoryItem{
		ID:        uuid.NewString(),
		Kind:      kind,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
