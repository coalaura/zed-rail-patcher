// Package gui presents the same offline job on each operating system's UI thread.
package gui

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

type Update struct {
	Percent int
	Text    string
	Done    bool
}

func Run(title string, job func(func(int, string), func() string) error) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	err := openWindow(title)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	updates := make(chan Update, 16)
	picker := make(chan chan string)
	status := 0

	go func() {
		report := func(percent int, message string) {
			updates <- Update{Percent: percent, Text: message}
		}

		choose := func() string {
			reply := make(chan string)
			picker <- reply

			return <-reply
		}

		err := job(report, choose)
		if err != nil {
			updates <- Update{Percent: -1, Text: "Could not complete: " + err.Error(), Done: true}

			return
		}

		updates <- Update{Percent: 100, Text: "Complete. You can close this window.", Done: true}
	}()

	var (
		log      strings.Builder
		progress int
	)

	for windowOpen() {
		select {
		case reply := <-picker:
			reply <- pickTarget()
		case update := <-updates:
			if update.Percent >= 0 {
				progress = update.Percent
			} else {
				status = 1
			}

			log.WriteString(update.Text)
			log.WriteByte('\n')

			show(log.String(), progress, update.Done)
		default:
			time.Sleep(16 * time.Millisecond)
		}
	}

	return status
}
