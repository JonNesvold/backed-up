package main

import (
	"log/slog"

	"backed-up/internal/adb"
	"backed-up/internal/notify"
)

type watchParams struct {
	Client  adb.Client
	Notify  notify.Client
	Capture captureParams
}

// watch waits for the phone, asks with a notification whether to back up,
// runs capture on a click, then waits for the phone to be unplugged and repeats.
// A failed capture is reported by notification and watching goes on; it is not retried.
// A failure of adb waiting or of notify-send ends watch.
func watch(params watchParams) error {
	slog.Info("watch start")
	for {
		err := params.Client.WaitForDevice()
		if err != nil {
			return err
		}
		slog.Info("watch device connected")
		chosen, err := params.Notify.Ask(notify.AskParams{Title: "backed-up", Body: "Phone connected. Click to run backup.", Action: "Run backup"})
		if err != nil {
			return err
		}
		if chosen {
			err = watchCapture(params)
			if err != nil {
				return err
			}
		} else {
			slog.Info("watch backup declined")
		}
		err = params.Client.WaitForDisconnect()
		if err != nil {
			return err
		}
		slog.Info("watch device disconnected")
	}
}

// watchCapture runs capture and reports the result by notification.
// It returns an error only when the notification itself fails.
func watchCapture(params watchParams) error {
	captureErr := capture(params.Capture)
	if captureErr != nil {
		slog.Error("watch capture failed", "err", captureErr)
		return params.Notify.Tell(notify.TellParams{Title: "backed-up: backup failed", Body: captureErr.Error(), Urgency: "critical"})
	}
	slog.Info("watch capture done")
	return params.Notify.Tell(notify.TellParams{Title: "backed-up", Body: "Backup done.", Urgency: "normal"})
}
