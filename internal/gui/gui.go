// Package gui runs the offline installer with native controls on the UI thread.
package gui

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

type Review struct {
	Action  string
	Version string
	Target  string
}

type confirmation struct {
	review Review
	reply  chan bool
}

type update struct {
	percent int
	text    string
	done    bool
	err     error
}

var ErrCancelled = errors.New("cancelled")

func (review Review) title() string {
	return review.Action + "?"
}

func (review Review) detail() string {
	return review.Version + "\n\n" + review.Target
}

func Run(title string, job func(func(int, string), func() string, func(Review) bool) error) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	err := openWindow(title)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	updates := make(chan update)
	picker := make(chan chan string)
	reviews := make(chan confirmation)

	go func() {
		report := func(percent int, message string) {
			updates <- update{percent: percent, text: message}
		}

		choose := func() string {
			reply := make(chan string)
			picker <- reply

			return <-reply
		}

		confirm := func(review Review) bool {
			reply := make(chan bool)
			reviews <- confirmation{review: review, reply: reply}

			return <-reply
		}

		updates <- update{done: true, err: job(report, choose, confirm)}
	}()

	var (
		log     strings.Builder
		percent int
		status  int
	)

	for windowOpen() {
		select {
		case reply := <-picker:
			reply <- pickTarget()
		case request := <-reviews:
			request.reply <- confirmAction(request.review)
		case event := <-updates:
			heading := "Preparing"

			switch {
			case errors.Is(event.err, ErrCancelled):
				return 0
			case event.err != nil:
				status = 1
				heading = "Could not finish"
				event.text = event.err.Error()
			case event.done:
				percent = 100
				heading = "Finished"
			default:
				percent = event.percent
				if percent > 5 {
					heading = "In progress"
				}
			}

			if event.text != "" {
				log.WriteString(event.text)
				log.WriteByte('\n')
			}

			show(heading, log.String(), percent, event.done)
		default:
			time.Sleep(16 * time.Millisecond)
		}
	}

	return status
}
