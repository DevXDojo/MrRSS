//go:build !server

package desktopapi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func TestWindowsSpeechBoundary(t *testing.T) {
	s := &DesktopCapabilities{}
	for _, text := range []string{"", "invalid\x00text", strings.Repeat("a", 721)} {
		if err := s.SpeakWindows(t.Context(), "id", text, 1); err == nil {
			t.Fatal("accepted invalid text")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.SpeakWindows(ctx, "id", "text", 1); err == nil {
		t.Fatal("accepted cancelled request")
	}
}

func TestEnumerateWindowsVoices(t *testing.T) {
	s := &DesktopCapabilities{}
	voices, err := s.WindowsVoices(t.Context())
	if err != nil {
		t.Skipf("SAPI unavailable: %v", err)
	}
	t.Logf("SAPI exposes %d voices", len(voices))
	for _, voice := range voices {
		if voice.ID == "" || voice.Name == "" {
			t.Fatal("invalid voice")
		}
	}
	if err := s.SpeakWindows(t.Context(), "unknown voice", "test", 1); err == nil {
		t.Fatal("accepted a non-enumerated voice")
	}
}

func TestWindowsSpeechToMemory(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	tested := false
	err := withWindowsVoices(ctx, func(speaker, token *ole.IDispatch, voice WindowsVoice) (bool, error) {
		// Only use the built-in offline test voice. Never play on the speakers.
		if !strings.HasSuffix(voice.ID, `\TTS_MS_EN-US_DAVID_11.0`) {
			return false, nil
		}
		tested = true
		obj, err := oleutil.CreateObject("SAPI.SpMemoryStream")
		if err != nil {
			return true, err
		}
		defer obj.Release()
		stream, err := obj.QueryInterface(ole.IID_IDispatch)
		if err != nil {
			return true, err
		}
		defer stream.Release()
		if err := discardResult(oleutil.PutPropertyRef(speaker, "AudioOutputStream", stream)); err != nil {
			return true, err
		}
		if err := discardResult(oleutil.PutPropertyRef(speaker, "Voice", token)); err != nil {
			return true, err
		}
		return true, speakWindowsText(ctx, speaker, "<plain text")
	})
	if !tested {
		t.Skip("built-in Windows test voice unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
}
