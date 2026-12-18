//go:build !server

package desktopapi

import (
	"context"
	"errors"
	"math"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

type WindowsVoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SAPI objects are apartment-bound. Keep all COM calls, including cancellation
// and release, on the same thread and serialize chunks across rapid seeks.
var speechSlot = make(chan struct{}, 1)
var speechPaused atomic.Bool

func withWindowsVoices(ctx context.Context, visit func(*ole.IDispatch, *ole.IDispatch, WindowsVoice) (bool, error)) error {
	select {
	case speechSlot <- struct{}{}:
		defer func() { <-speechSlot }()
	case <-ctx.Done():
		return ctx.Err()
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var hr *ole.OleError
		if !errors.As(err, &hr) || hr.Code() != 1 {
			return err
		} // S_FALSE also requires uninitialization.
	}
	defer ole.CoUninitialize()
	obj, err := oleutil.CreateObject("SAPI.SpVoice")
	if err != nil {
		return err
	}
	defer obj.Release()
	speaker, err := obj.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer speaker.Release()
	list, err := oleutil.CallMethod(speaker, "GetVoices")
	if err != nil {
		return err
	}
	defer list.Clear()
	tokens := list.ToIDispatch()
	if tokens == nil {
		return errors.New("missing SAPI voice collection")
	}
	count, err := oleutil.GetProperty(tokens, "Count")
	if err != nil {
		return err
	}
	defer count.Clear()
	for i := 0; i < int(count.Val); i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		token, err := oleutil.CallMethod(tokens, "Item", i)
		if err != nil {
			continue
		}
		voice := token.ToIDispatch()
		if voice == nil {
			token.Clear()
			continue
		}
		info := windowsVoiceInfo(voice)
		if info.ID != "" && info.Name != "" {
			done, err := visit(speaker, voice, info)
			token.Clear()
			if err != nil || done {
				return err
			}
		} else {
			token.Clear()
		}
	}
	return nil
}

func windowsVoiceInfo(token *ole.IDispatch) WindowsVoice {
	id, err := oleutil.GetProperty(token, "Id")
	if err != nil {
		return WindowsVoice{}
	}
	defer id.Clear()
	name, err := oleutil.CallMethod(token, "GetDescription")
	if err != nil {
		return WindowsVoice{}
	}
	defer name.Clear()
	return WindowsVoice{ID: id.ToString(), Name: name.ToString()}
}

func (s *DesktopCapabilities) WindowsVoices(ctx context.Context) ([]WindowsVoice, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	voices := []WindowsVoice{}
	err := withWindowsVoices(ctx, func(_, _ *ole.IDispatch, voice WindowsVoice) (bool, error) {
		voices = append(voices, voice)
		return false, nil
	})
	return voices, err
}

func (s *DesktopCapabilities) PauseWindowsSpeech(paused bool) { speechPaused.Store(paused) }

func (s *DesktopCapabilities) SpeakWindows(ctx context.Context, id, text string, rate float64) error {
	if id == "" || text == "" || len(text) > 720 || strings.ContainsRune(text, 0) || math.IsNaN(rate) || rate < 0.5 || rate > 2 {
		return errors.New("invalid speech request")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	speechPaused.Store(false)
	found := false
	err := withWindowsVoices(ctx, func(speaker, token *ole.IDispatch, voice WindowsVoice) (bool, error) {
		if voice.ID != id {
			return false, nil
		}
		found = true
		// Resolve only enumerated tokens. Never accept a registry path to load.
		if err := discardResult(oleutil.PutPropertyRef(speaker, "Voice", token)); err != nil {
			return true, err
		}
		if err := discardResult(oleutil.PutProperty(speaker, "Rate", int(math.Round(5*math.Log2(rate))))); err != nil {
			return true, err
		}
		return true, speakWindowsText(ctx, speaker, text)
	})
	if err == nil && !found {
		return errors.New("Windows voice unavailable")
	}
	return err
}

func discardResult(result *ole.VARIANT, err error) error {
	if result != nil {
		result.Clear()
	}
	return err
}

func speakWindowsText(ctx context.Context, speaker *ole.IDispatch, text string) error {
	const async, purge, plainText = 1, 2, 16
	if err := ctx.Err(); err != nil {
		return err
	}
	// Never interpret article text as SAPI markup, SSML or filenames.
	if err := discardResult(oleutil.CallMethod(speaker, "Speak", text, async|plainText)); err != nil {
		return err
	}
	defer func() { _ = discardResult(oleutil.CallMethod(speaker, "Speak", "", async|purge|plainText)) }()
	paused := false
	for ctx.Err() == nil {
		if want := speechPaused.Load(); want != paused {
			method := "Resume"
			if want {
				method = "Pause"
			}
			if err := discardResult(oleutil.CallMethod(speaker, method)); err != nil {
				return err
			}
			paused = want
		}
		done, err := oleutil.CallMethod(speaker, "WaitUntilDone", 75)
		if err != nil {
			return err
		}
		complete := done.Val != 0
		done.Clear()
		if complete {
			status, err := oleutil.GetProperty(speaker, "Status")
			if err != nil {
				return err
			}
			defer status.Clear()
			if status.ToIDispatch() == nil {
				return errors.New("missing Windows speech status")
			}
			code, err := oleutil.GetProperty(status.ToIDispatch(), "LastHResult")
			if err != nil {
				return err
			}
			defer code.Clear()
			if int32(code.Val) < 0 {
				return errors.New("Windows speech failed")
			}
			return nil
		}
	}
	return ctx.Err()
}
