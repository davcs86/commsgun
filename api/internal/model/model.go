// Package model holds the types shared by the store, handlers and worker.
package model

import (
	"slices"
	"time"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
)

var channels = []Channel{ChannelEmail, ChannelSMS}

// Channels returns a copy of every channel, in the order the admin API reports them.
func Channels() []Channel { return slices.Clone(channels) }

func (c Channel) Valid() bool { return slices.Contains(channels, c) }

type State string

const (
	StateQueued     State = "queued"
	StateSending    State = "sending"
	StateSent       State = "sent"
	StateDelivered  State = "delivered"
	StateBounced    State = "bounced"
	StateComplained State = "complained"
	StateFailed     State = "failed"
	StateExpired    State = "expired"
)

var states = []State{StateQueued, StateSending, StateSent, StateDelivered, StateBounced, StateComplained, StateFailed, StateExpired}

// States returns a copy of every state, in the order the admin API reports them.
func States() []State { return slices.Clone(states) }

func (s State) Valid() bool { return slices.Contains(states, s) }

type ErrorType string

const (
	ErrTimeout             ErrorType = "timeout"
	ErrNetwork             ErrorType = "network"
	ErrProviderUnavailable ErrorType = "provider_unavailable"
	ErrProviderRejected    ErrorType = "provider_rejected"
	ErrInvalidRecipient    ErrorType = "invalid_recipient"
	ErrSenderNotVerified   ErrorType = "sender_not_verified"
	ErrAuth                ErrorType = "auth"
	ErrBounced             ErrorType = "bounced"
	ErrComplained          ErrorType = "complained"
	ErrExpired             ErrorType = "expired"
	ErrUnknown             ErrorType = "unknown"
)

type SessionKind string

const (
	KindLocal SessionKind = "local"
	KindOIDC  SessionKind = "oidc"
)

type Outcome string

const (
	OutcomeAccepted  Outcome = "accepted"
	OutcomeRetryable Outcome = "retryable"
	OutcomePermanent Outcome = "permanent"
)

// Limits are a provider's caps per UTC minute, day and calendar month; 0 means none.
type Limits struct{ PerMinute, PerDay, PerMonth int }

// Message is the admin API shape; bodies are never part of it. Nil pointers serialise as null.
type Message struct {
	ID                string     `json:"id"`
	RequestID         string     `json:"request_id"`
	App               string     `json:"app"`
	Channel           Channel    `json:"channel"`
	Recipient         string     `json:"recipient"`
	Sender            string     `json:"sender"`
	State             State      `json:"state"`
	HoldReason        *string    `json:"hold_reason"`
	Attempts          int        `json:"attempts"`
	ErrorType         *ErrorType `json:"error_type"`
	Provider          *string    `json:"provider"`
	ProviderMessageID *string    `json:"provider_message_id"`
	BodyBytes         int        `json:"body_bytes"`
	CreatedAt         time.Time  `json:"created_at"`
	SentAt            *time.Time `json:"sent_at"`
	FinalAt           *time.Time `json:"final_at"`
	ExpiresAt         time.Time  `json:"expires_at"`
	NextAttemptAt     *time.Time `json:"next_attempt_at"`
	SourceIP          string     `json:"source_ip"`
	ProviderLabel     *string    `json:"provider_label"`
}

type Attempt struct {
	N              int        `json:"n"`
	StartedAt      time.Time  `json:"started_at"`
	DurationMS     int64      `json:"duration_ms"`
	Outcome        Outcome    `json:"outcome"`
	ErrorType      *ErrorType `json:"error_type"`
	ProviderStatus *int       `json:"provider_status"`
	ProviderError  *string    `json:"provider_error"`
	Message        string     `json:"message"`
	Provider       *string    `json:"provider"`
	ProviderLabel  *string    `json:"provider_label"`
}
