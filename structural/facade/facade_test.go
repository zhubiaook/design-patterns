package facade

import (
	"strings"
	"testing"
)

func TestVideoConverterFacade(t *testing.T) {
	converter := NewVideoConverter()

	// Simple one-line usage - all complexity hidden
	result, err := converter.Convert("movie.mp4", "ogg")
	if err != nil {
		t.Fatalf("Conversion failed: %v", err)
	}

	if result.Format != "ogg" {
		t.Errorf("Expected ogg format, got %s", result.Format)
	}

	if !result.AudioFixed {
		t.Error("Audio should be fixed")
	}

	if !strings.Contains(result.Name, "ogg") {
		t.Errorf("Output filename should have ogg extension: %s", result.Name)
	}
}

func TestVideoConverterOggToMp4(t *testing.T) {
	converter := NewVideoConverter()

	result, err := converter.Convert("video.ogg", "mp4")
	if err != nil {
		t.Fatalf("Conversion failed: %v", err)
	}

	if result.Format != "mp4" {
		t.Errorf("Expected mp4 format, got %s", result.Format)
	}
}

func TestVideoConverterInvalidFormat(t *testing.T) {
	converter := NewVideoConverter()

	_, err := converter.Convert("movie.mp4", "avi")
	if err == nil {
		t.Error("Expected error for unsupported format")
	}
}

func TestEmailServiceFacade(t *testing.T) {
	emailService := NewEmailService()

	// Simple one-line usage
	err := emailService.Send("user@example.com", "Welcome!", "Hello there")
	if err != nil {
		t.Errorf("Send failed: %v", err)
	}

	// Template-based email
	err = emailService.SendWithTemplate("user@example.com", "welcome_email", map[string]any{
		"name": "John",
	})
	if err != nil {
		t.Errorf("SendWithTemplate failed: %v", err)
	}
}

func TestSubsystemsDirectly(t *testing.T) {
	// For testing purposes, we can also use subsystems directly
	// But in production, we'd use the facade

	file := NewVideoFile("test.mp4")
	if file.format != "mp4" {
		t.Errorf("Expected mp4 format, got %s", file.format)
	}

	factory := &CodecFactory{}
	codec := factory.Extract(file)
	if codec.GetType() != "mp4" {
		t.Errorf("Expected mp4 codec, got %s", codec.GetType())
	}

	decoded := codec.Decode([]byte("test"))
	if !strings.Contains(string(decoded), "decoded") {
		t.Error("Expected decoded data")
	}
}
