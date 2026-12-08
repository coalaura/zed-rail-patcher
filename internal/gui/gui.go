// Package gui presents a read-only review before running an installer transaction.
package gui

import (
	"fmt"
	"os"
	"strings"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"railpatch/internal/install"
)

const (
	checking page = iota
	selecting
	reviewing
	working
	finished
)

type Config struct {
	Version, Target   string
	RestoreOnly, Demo bool
	OpenError         error
	Inspect           func(string) install.Inspection
	Execute           func(install.Inspection, install.Action, install.Report) error
}

type page uint8

type update struct {
	inspection *install.Inspection
	path       string
	picked     bool
	percent    int
	message    string
	done       bool
	err        error
}

type wizard struct {
	Config
	page                                           page
	inspection                                     install.Inspection
	action                                         install.Action
	log                                            []string
	percent                                        int
	failure                                        error
	details, picking, closing                      bool
	path                                           widget.Editor
	list                                           widget.List
	primary, secondary, browse, change, disclosure widget.Clickable
	backupChoices                                  []widget.Clickable
	theme                                          *material.Theme
	window                                         *app.Window
	owner                                          uintptr
	updates                                        chan update
	stopped                                        chan struct{}
	transaction                                    <-chan error
}

func (w *wizard) enter(p page) {
	w.page = p
	w.details = false
	w.list.Position = layout.Position{}
}

func (w *wizard) send(u update) {
	select {
	case <-w.stopped:
	case w.updates <- u:
		w.window.Invalidate()
	}
}

func (w *wizard) check(path string) {
	w.enter(checking)
	w.failure = nil

	go func() {
		i := w.Inspect(path)
		w.send(update{inspection: &i})
	}()
}

func (w *wizard) apply() {
	if w.page != reviewing {
		return
	}

	action := w.inspection.Action(w.RestoreOnly)
	if action == install.NoAction {
		return
	}

	w.action = action
	w.log = nil
	w.percent = 0
	w.failure = nil
	w.enter(working)
	review := w.inspection
	completed := make(chan error, 1)
	w.transaction = completed

	go func() {
		err := w.Execute(review, action, func(percent int, message string) {
			w.send(update{percent: percent, message: message})
		})

		completed <- err
		w.send(update{done: true, err: err})
	}()
}

func (w *wizard) receive(u update) {
	switch {
	case u.picked:
		w.picking = false

		if u.path != "" {
			w.path.SetText(u.path)
			w.check(u.path)
		}
	case u.inspection != nil:
		w.inspection = *u.inspection
		w.backupChoices = make([]widget.Clickable, len(w.inspection.Choices))

		if w.inspection.Target != "" {
			w.path.SetText(w.inspection.Target)
		}

		if w.inspection.State == install.Unchecked {
			w.enter(selecting)
		} else {
			w.enter(reviewing)
		}
	case u.done:
		w.transaction = nil
		w.failure = u.err
		w.enter(finished)
	case u.message != "":
		w.log = append(w.log, u.message)
		w.percent = u.percent
	}
}

func (w *wizard) buttons(gtx layout.Context) {
	if w.page == reviewing {
		for idx := range w.backupChoices {
			if w.backupChoices[idx].Clicked(gtx) {
				w.inspection.Selected = idx
				w.inspection.Backup = w.inspection.RestorePoint().Path
			}
		}
	}

	if w.disclosure.Clicked(gtx) {
		w.details = !w.details
	}

	if w.picking {
		return
	}

	if w.change.Clicked(gtx) && w.page == reviewing {
		w.inspection.Reason = ""
		w.enter(selecting)
	}

	if w.browse.Clicked(gtx) && w.page == selecting {
		w.picking = true
		owner := w.owner

		go func() {
			var path string

			w.window.Run(func() {
				path = pickTarget(owner)
			})

			w.send(update{picked: true, path: path})
		}()
	}

	if w.secondary.Clicked(gtx) {
		switch w.page {
		case reviewing, selecting, checking:
			w.closing = true
		case finished:
			if (w.failure != nil || (w.action == install.Restore && !w.RestoreOnly && !w.Demo)) && w.OpenError == nil {
				w.check(w.inspection.Target)
			}
		}
	}

	if w.primary.Clicked(gtx) {
		switch w.page {
		case selecting:
			w.check(strings.TrimSpace(w.path.Text()))
		case reviewing:
			if w.inspection.Action(w.RestoreOnly) == install.NoAction {
				w.closing = true
			} else {
				w.apply()
			}
		case finished:
			w.closing = true
		}
	}
}

func (w *wizard) caption() string {
	stage := [...]string{"Checking", "Select installation", "Review", "Progress", "Finished"}[w.page]
	return "Zed Rail — " + stage
}

func (w *wizard) loop() error {
	w.window.Option(app.Title("Zed Rail"), app.Size(620, 490), app.MinSize(460, 360))

	if w.OpenError != nil {
		w.failure = w.OpenError
		w.enter(finished)
	} else {
		w.check(w.Target)
	}

	var (
		ops   op.Ops
		title string
	)

	for {
		switch e := w.window.Event().(type) {
		case app.DestroyEvent:
			close(w.stopped)

			if w.transaction != nil {
				// Closing the window must not terminate an in-flight atomic replacement.
				w.failure = <-w.transaction
			}

			if e.Err != nil {
				return e.Err
			}

			return w.failure
		case app.ViewEvent:
			w.owner = nativeView(e)
		case app.FrameEvent:
		drain:
			for {
				select {
				case u := <-w.updates:
					w.receive(u)
				default:
					break drain
				}
			}

			gtx := app.NewContext(&ops, e)
			w.buttons(gtx)
			w.draw(gtx)
			e.Frame(gtx.Ops)

			next := w.caption()
			if next != title {
				title = next
				w.window.Option(app.Title(title))
			}

			if w.closing {
				w.window.Perform(system.ActionClose)
			}
		}
	}
}

func Run(config Config) {
	go func() {
		w := newWizard(config)

		err := w.loop()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		os.Exit(0)
	}()

	app.Main()
}

func newWizard(config Config) *wizard {
	w := &wizard{Config: config, theme: newTheme(), window: new(app.Window), updates: make(chan update, 16), stopped: make(chan struct{})}
	w.path.SingleLine = true
	w.path.SetText(config.Target)
	w.list.Axis = layout.Vertical

	return w
}
