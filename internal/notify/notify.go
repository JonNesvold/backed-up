// Package notify shows desktop notifications through notify-send.
// Every call is logged; every failure is returned, never retried.
package notify

import (
	"fmt"
	"log/slog"

	"backed-up/internal/command"
	"backed-up/internal/core"
)

// Client runs notify-send.
type Client struct {
	Bin string
}

// AskParams holds the arguments for Ask.
type AskParams struct {
	Title  string
	Body   string
	Action string
}

// Ask shows a notification whose default action is labelled Action, and blocks
// until it is clicked or closed. It returns true when the action was chosen.
func (c Client) Ask(params AskParams) (bool, error) {
	args := core.NotifyAskArgs(core.NotifyAskArgsParams{Title: params.Title, Body: params.Body, Action: params.Action})
	slog.Info("notify ask", "title", params.Title, "action", params.Action)
	out, err := command.Run(command.RunParams{Bin: c.Bin, Args: args})
	if err != nil {
		slog.Error("notify ask failed", "err", err, "stderr", out.Stderr)
		return false, fmt.Errorf("notify-send ask: %w: %s", err, out.Stderr)
	}
	chosen := core.NotifyChoseDefault(out.Stdout)
	slog.Info("notify ask done", "chosen", chosen)
	return chosen, nil
}

// TellParams holds the arguments for Tell.
type TellParams struct {
	Title   string
	Body    string
	Urgency string
}

// Tell shows a notification and returns at once.
func (c Client) Tell(params TellParams) error {
	args := core.NotifyTellArgs(core.NotifyTellArgsParams{Title: params.Title, Body: params.Body, Urgency: params.Urgency})
	slog.Info("notify tell", "title", params.Title, "urgency", params.Urgency)
	out, err := command.Run(command.RunParams{Bin: c.Bin, Args: args})
	if err != nil {
		slog.Error("notify tell failed", "err", err, "stderr", out.Stderr)
		return fmt.Errorf("notify-send tell: %w: %s", err, out.Stderr)
	}
	slog.Info("notify tell done", "title", params.Title)
	return nil
}
