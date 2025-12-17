// Package facade demonstrates the Facade pattern
//
// CHARACTERISTICS:
// - Provides simplified interface to complex subsystem
// - Hides complexity behind simple interface
// - One entry point for subsystem
//
// PURPOSE:
// Use Facade when:
// - You want to provide simple interface to complex subsystem
// - There are many dependencies between clients and implementation classes
// - You want to layer your subsystems
//
// BENEFITS:
// - Shields clients from subsystem complexity
// - Promotes weak coupling between subsystem and clients
// - Easier to use, understand, and test
// - Doesn't prevent access to subsystem if needed
//
// Reference: High-level APIs that wrap complex operations
// Real-world examples: json.Marshal (wraps complex encoding logic)
// Examples: http.ListenAndServe(), json.Marshal(), exec.Command()
package facade

import (
	"errors"
	"fmt"
	"strings"
)

// === Complex Subsystem Components ===

// VideoFile represents raw video data
type VideoFile struct {
	name     string
	data     []byte
	format   string
	duration int // seconds
}

func NewVideoFile(name string) *VideoFile {
	return &VideoFile{
		name:     name,
		format:   getFormat(name),
		data:     []byte("raw video data"),
		duration: 120,
	}
}

func getFormat(name string) string {
	parts := strings.Split(name, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return "unknown"
}

// CodecFactory creates video codecs
type CodecFactory struct{}

func (f *CodecFactory) Extract(file *VideoFile) Codec {
	switch file.format {
	case "mp4":
		return &MPEG4Codec{}
	case "ogg":
		return &OGGCodec{}
	default:
		return &MPEG4Codec{}
	}
}

// Codec interface for video encoding/decoding
type Codec interface {
	GetType() string
	Decode(data []byte) []byte
	Encode(data []byte) []byte
}

// MPEG4Codec handles MP4 video
type MPEG4Codec struct{}

func (c *MPEG4Codec) GetType() string           { return "mp4" }
func (c *MPEG4Codec) Decode(data []byte) []byte { return append([]byte("decoded_mp4:"), data...) }
func (c *MPEG4Codec) Encode(data []byte) []byte { return append([]byte("encoded_mp4:"), data...) }

// OGGCodec handles OGG video
type OGGCodec struct{}

func (c *OGGCodec) GetType() string           { return "ogg" }
func (c *OGGCodec) Decode(data []byte) []byte { return append([]byte("decoded_ogg:"), data...) }
func (c *OGGCodec) Encode(data []byte) []byte { return append([]byte("encoded_ogg:"), data...) }

// BitrateReader reads video bitrate
type BitrateReader struct{}

func (r *BitrateReader) Read(file *VideoFile, codec Codec) []byte {
	// Simulate reading and converting bitrate
	return codec.Decode(file.data)
}

func (r *BitrateReader) Convert(buffer []byte, codec Codec) []byte {
	return codec.Encode(buffer)
}

// AudioMixer handles audio processing
type AudioMixer struct{}

func (m *AudioMixer) Fix(result *VideoResult) *VideoResult {
	result.AudioFixed = true
	return result
}

// VideoResult represents the processed video
type VideoResult struct {
	Name       string
	Data       []byte
	Format     string
	AudioFixed bool
}

// === Facade ===

// VideoConverter is the facade that simplifies video conversion
// Similar to how json.Marshal() hides the complexity of encoding
type VideoConverter struct {
	codecFactory  *CodecFactory
	bitrateReader *BitrateReader
	audioMixer    *AudioMixer
}

func NewVideoConverter() *VideoConverter {
	return &VideoConverter{
		codecFactory:  &CodecFactory{},
		bitrateReader: &BitrateReader{},
		audioMixer:    &AudioMixer{},
	}
}

// Convert is the simple facade method that hides all complexity
// Client only needs to call this one method
func (v *VideoConverter) Convert(filename, targetFormat string) (*VideoResult, error) {
	// Step 1: Load the file
	file := NewVideoFile(filename)
	if file.format == "unknown" {
		return nil, errors.New("unknown video format")
	}

	// Step 2: Extract source codec
	sourceCodec := v.codecFactory.Extract(file)
	fmt.Printf("Converting from %s format\n", sourceCodec.GetType())

	// Step 3: Get target codec
	var targetCodec Codec
	switch targetFormat {
	case "mp4":
		targetCodec = &MPEG4Codec{}
	case "ogg":
		targetCodec = &OGGCodec{}
	default:
		return nil, errors.New("unsupported target format: " + targetFormat)
	}

	// Step 4: Read and decode source
	buffer := v.bitrateReader.Read(file, sourceCodec)

	// Step 5: Encode to target format
	converted := v.bitrateReader.Convert(buffer, targetCodec)

	// Step 6: Create result
	result := &VideoResult{
		Name:   strings.Replace(filename, file.format, targetFormat, 1),
		Data:   converted,
		Format: targetFormat,
	}

	// Step 7: Fix audio
	result = v.audioMixer.Fix(result)

	fmt.Printf("Conversion complete: %s\n", result.Name)
	return result, nil
}

// === Another Facade Example: Email Service ===

// EmailService is a facade for sending emails
// Hides SMTP connection, template rendering, attachment handling
type EmailService struct{}

func NewEmailService() *EmailService {
	return &EmailService{}
}

// Send is the simple facade method
func (e *EmailService) Send(to, subject, body string) error {
	// In real implementation, this would:
	// 1. Validate email addresses
	// 2. Connect to SMTP server
	// 3. Render templates
	// 4. Handle attachments
	// 5. Manage retries
	// 6. Log delivery status
	fmt.Printf("Email sent to %s: %s\n", to, subject)
	return nil
}

// SendWithTemplate is another facade method for templated emails
func (e *EmailService) SendWithTemplate(to, templateName string, data map[string]any) error {
	// Hide template loading and rendering complexity
	fmt.Printf("Template email sent to %s using %s\n", to, templateName)
	return nil
}
