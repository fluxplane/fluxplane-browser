package cdp

import (
	"context"
	"errors"
	"testing"

	browser "github.com/fluxplane/fluxplane-browser"
)

func TestValidateBrowserURL(t *testing.T) {
	for _, raw := range []string{"about:blank", "https://example.com", "http://localhost:8080"} {
		if err := validateBrowserURL(raw); err != nil {
			t.Fatalf("validateBrowserURL(%q): %v", raw, err)
		}
	}
	for _, raw := range []string{"", "ftp://example.com", "https://"} {
		if err := validateBrowserURL(raw); err == nil {
			t.Fatalf("validateBrowserURL(%q) succeeded, want error", raw)
		}
	}
}

func TestAuthorizeNormalizesEmptyTarget(t *testing.T) {
	var got string
	manager := &Manager{authorizeURL: func(_ context.Context, target string) error {
		got = target
		return nil
	}}
	if err := manager.authorize(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if got != "*" {
		t.Fatalf("target = %q, want *", got)
	}
}

func TestAuthorizePropagatesError(t *testing.T) {
	deny := errors.New("deny")
	manager := &Manager{authorizeURL: func(context.Context, string) error { return deny }}
	if err := manager.authorize(context.Background(), "https://example.com"); !errors.Is(err, deny) {
		t.Fatalf("authorize error = %v, want %v", err, deny)
	}
}

func TestWriteArtifactUsesInjectedWriter(t *testing.T) {
	var got browser.ArtifactWriteRequest
	manager := &Manager{artifactWriter: browser.ArtifactWriterFunc(func(_ context.Context, req browser.ArtifactWriteRequest) (browser.Artifact, error) {
		got = req
		return browser.Artifact{Path: "artifacts/shot.png"}, nil
	})}
	artifact, err := manager.writeArtifact(context.Background(), "browser-1", "screenshot", ".png", "image/png", []byte("png"))
	if err != nil {
		t.Fatal(err)
	}
	if got.SessionID != "browser-1" || got.Prefix != "screenshot" || got.Ext != ".png" || got.MediaType != "image/png" || string(got.Data) != "png" {
		t.Fatalf("request = %+v", got)
	}
	if artifact.SessionID != "browser-1" || artifact.Path != "artifacts/shot.png" || artifact.MediaType != "image/png" || artifact.Bytes != 3 {
		t.Fatalf("artifact = %+v", artifact)
	}
}
