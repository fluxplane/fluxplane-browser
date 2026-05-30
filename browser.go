// Package browser defines browser automation contracts.
package browser

import (
	"context"
	"time"
)

// Manager owns browser session lifecycle and automation IO.
type Manager interface {
	Open(context.Context, OpenRequest) (OpenResult, error)
	Navigate(context.Context, SessionRequest) (PageResult, error)
	Click(context.Context, SelectorRequest) (PageResult, error)
	Type(context.Context, TypeRequest) (PageResult, error)
	Select(context.Context, SelectRequest) (PageResult, error)
	Read(context.Context, ReadRequest) (ReadResult, error)
	Screenshot(context.Context, SessionRequest) (Artifact, error)
	Evaluate(context.Context, EvaluateRequest) (EvaluateResult, error)
	Wait(context.Context, WaitRequest) (PageResult, error)
	Scroll(context.Context, ScrollRequest) (PageResult, error)
	Hover(context.Context, SelectorRequest) (PageResult, error)
	Back(context.Context, SessionRequest) (PageResult, error)
	Forward(context.Context, SessionRequest) (PageResult, error)
	PDF(context.Context, SessionRequest) (Artifact, error)
	Close(context.Context, SessionRequest) error
}

// URLAuthorizer authorizes browser network access targets.
type URLAuthorizer func(context.Context, string) error

// ArtifactWriter persists browser artifacts.
type ArtifactWriter interface {
	WriteArtifact(context.Context, ArtifactWriteRequest) (Artifact, error)
}

// ArtifactWriterFunc adapts a function to ArtifactWriter.
type ArtifactWriterFunc func(context.Context, ArtifactWriteRequest) (Artifact, error)

func (f ArtifactWriterFunc) WriteArtifact(ctx context.Context, req ArtifactWriteRequest) (Artifact, error) {
	return f(ctx, req)
}

type ArtifactWriteRequest struct {
	SessionID   string
	Prefix      string
	Ext         string
	MediaType   string
	Description string
	Data        []byte
}

type OpenRequest struct {
	URL     string
	Width   int
	Height  int
	Timeout time.Duration
}

type SessionRequest struct {
	SessionID string
	URL       string
	Timeout   time.Duration
}

type SelectorRequest struct {
	SessionID string
	Selector  string
	Timeout   time.Duration
}

type TypeRequest struct {
	SessionID string
	Selector  string
	Text      string
	Submit    bool
	Timeout   time.Duration
}

type SelectRequest struct {
	SessionID string
	Selector  string
	Values    []string
	Timeout   time.Duration
}

type ReadRequest struct {
	SessionID string
	Selector  string
	Timeout   time.Duration
}

type EvaluateRequest struct {
	SessionID string
	Script    string
	Timeout   time.Duration
}

type WaitRequest struct {
	SessionID string
	Selector  string
	Duration  time.Duration
	Timeout   time.Duration
}

type ScrollRequest struct {
	SessionID string
	X         int
	Y         int
	Timeout   time.Duration
}

type OpenResult struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url,omitempty"`
	Title     string `json:"title,omitempty"`
}

type PageResult struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url,omitempty"`
	Title     string `json:"title,omitempty"`
}

type ReadResult struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url,omitempty"`
	Title     string `json:"title,omitempty"`
	Text      string `json:"text,omitempty"`
	HTML      string `json:"html,omitempty"`
}

type Artifact struct {
	SessionID   string `json:"session_id"`
	Path        string `json:"path,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
	Bytes       int    `json:"bytes,omitempty"`
	Description string `json:"description,omitempty"`
}

type EvaluateResult struct {
	SessionID string `json:"session_id"`
	Value     any    `json:"value,omitempty"`
}
