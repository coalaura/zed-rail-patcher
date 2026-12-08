package gui

import (
	"errors"
	"testing"

	"gioui.org/layout"

	"railpatch/internal/install"
)

type actionTest struct {
	name        string
	state       install.State
	restoreOnly bool
	want        install.Action
}

func TestWizardRequiresReviewAndExplicitAction(t *testing.T) {
	tests := []actionTest{
		{"stock", install.Stock, false, install.Apply},
		{"patched", install.Installed, false, install.Restore},
		{"restore stock", install.Stock, true, install.NoAction},
		{"verified backup", install.Recoverable, false, install.Restore},
		{"unknown", install.Unknown, false, install.NoAction},
		{"missing backup", install.InvalidBackup, false, install.NoAction},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := make(chan install.Action, 2)

			w := newWizard(Config{
				RestoreOnly: test.restoreOnly,
				Execute: func(review install.Inspection, action install.Action, report install.Report) error {
					if review.Target != "/test/editor" {
						return errors.New("wrong target")
					}

					calls <- action

					return nil
				},
			})

			w.receive(update{inspection: &install.Inspection{Target: "/test/editor", State: test.state}})

			if w.page != reviewing || len(calls) != 0 {
				t.Fatal("inspect must only review")
			}

			w.primary.Click()
			w.buttons(layout.Context{})

			if test.want == install.NoAction {
				if !w.closing || len(calls) != 0 {
					t.Fatal("blocked review ran an operation")
				}

				return
			}

			if w.page != working {
				t.Fatal("confirmation did not start a transaction")
			}

			w.apply() // A second click while busy must not start a second worker.
			<-w.transaction
			w.receive(<-w.updates)

			if len(calls) != 1 || <-calls != test.want || w.page != finished || w.failure != nil {
				t.Fatal("incorrect transaction result")
			}
		})
	}
}

func TestCancelReview(t *testing.T) {
	w := newWizard(Config{})
	w.receive(update{inspection: &install.Inspection{State: install.Installed}})
	w.secondary.Click()
	w.buttons(layout.Context{})

	if !w.closing {
		t.Fatal("Cancel must close the wizard")
	}
}

func TestReviewNewInstallationAfterRestore(t *testing.T) {
	w := newWizard(Config{
		Inspect: func(target string) install.Inspection {
			return install.Inspection{Target: target, State: install.Stock}
		},
	})

	w.page = finished
	w.action = install.Restore
	w.inspection = install.Inspection{Target: "/example", State: install.Installed}
	w.secondary.Click()
	w.buttons(layout.Context{})

	if w.page != checking {
		t.Fatal("expected a fresh preflight")
	}

	w.receive(<-w.updates)

	if w.page != reviewing || w.inspection.Action(false) != install.Apply || w.transaction != nil {
		t.Fatal("expected fresh install review with no writes")
	}
}
