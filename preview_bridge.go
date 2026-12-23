package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PreviewCommandEvent struct {
	ID   string         `json:"id"`
	Type string         `json:"type"`
	Args map[string]any `json:"args"`
}

type previewCommandResult struct {
	ok     bool
	data   string
	errMsg string
}

// PreviewCommandResult delivers the result of a preview command from the frontend.
func (s *StudioService) PreviewCommandResult(id string, ok bool, data string, errMsg string) error {
	s.previewCmdMu.Lock()
	ch, found := s.previewCmds[id]
	if found {
		delete(s.previewCmds, id)
	}
	s.previewCmdMu.Unlock()
	if !found || ch == nil {
		return errors.New("неизвестная команда превью")
	}
	select {
	case ch <- previewCommandResult{ok: ok, data: data, errMsg: errMsg}:
	default:
	}
	return nil
}

func (s *StudioService) dropPreviewCommand(id string) {
	s.previewCmdMu.Lock()
	delete(s.previewCmds, id)
	s.previewCmdMu.Unlock()
}

func (s *StudioService) failPreviewCommands(reason string) {
	s.previewCmdMu.Lock()
	pending := s.previewCmds
	s.previewCmds = nil
	s.previewCmdMu.Unlock()
	for _, ch := range pending {
		select {
		case ch <- previewCommandResult{ok: false, errMsg: reason}:
		default:
		}
	}
}

func (s *StudioService) aiPreviewCommand(ctx context.Context, kind string, args map[string]any, timeout time.Duration) (string, error) {
	app := s.app
	if app == nil {
		return "", errors.New("приложение ещё не готово")
	}
	if args == nil {
		args = map[string]any{}
	}
	s.previewCmdMu.Lock()
	s.previewCmdSeq++
	id := fmt.Sprintf("pc-%d", s.previewCmdSeq)
	ch := make(chan previewCommandResult, 1)
	if s.previewCmds == nil {
		s.previewCmds = map[string]chan previewCommandResult{}
	}
	s.previewCmds[id] = ch
	s.previewCmdMu.Unlock()
	app.Event.Emit("studio:preview-command", PreviewCommandEvent{ID: id, Type: kind, Args: args})
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		s.dropPreviewCommand(id)
		return "", errors.New("остановлено пользователем")
	case <-timer.C:
		s.dropPreviewCommand(id)
		secs := int(timeout / time.Second)
		if secs < 1 {
			secs = 1
		}
		return "", fmt.Errorf("превью не ответило за %d с — запущено ли превью?", secs)
	case res := <-ch:
		if !res.ok {
			msg := strings.TrimSpace(res.errMsg)
			if msg == "" {
				msg = "команда превью не выполнена"
			}
			return "", errors.New(msg)
		}
		return res.data, nil
	}
}
