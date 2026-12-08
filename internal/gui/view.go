package gui

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"railpatch/internal/install"
)

type C = layout.Context
type D = layout.Dimensions

//go:embed rail.png
var logoPNG []byte

var (
	ink    = rgb(0x262233)
	muted  = rgb(0x635E70)
	accent = rgb(0x655098)
	line   = rgb(0xE2DFE8)
	paper  = rgb(0xFBFAFD)
	white  = rgb(0xFFFFFF)
	logo   = loadLogo()
)

func (w *wizard) label(size unit.Sp, s string, color color.NRGBA, weight font.Weight) layout.Widget {
	return func(gtx C) D {
		style := material.Label(w.theme, size, s)
		style.Color = color
		style.Font.Weight = weight

		return style.Layout(gtx)
	}
}

func (w *wizard) button(b *widget.Clickable, s string, primary bool) layout.Widget {
	return func(gtx C) D {
		btn := material.Button(w.theme, b, s)
		btn.TextSize = 14
		btn.Font.Weight = font.Medium
		btn.CornerRadius = 7
		btn.Inset = layout.Inset{Top: 11, Bottom: 11, Left: 16, Right: 16}

		if !primary {
			btn.Color = accent
			btn.Background = rgb(0xF0EDF6)
		}

		return btn.Layout(gtx)
	}
}

func (w *wizard) draw(gtx C) D {
	paint.Fill(gtx.Ops, paper)

	return (layout.Flex{Axis: layout.Vertical}).Layout(gtx,
		layout.Rigid(w.header), layout.Rigid(rule),
		layout.Flexed(1, func(gtx C) D {
			items := w.body()

			return material.List(w.theme, &w.list).Layout(gtx, len(items), func(gtx C, i int) D {
				in := layout.Inset{Left: 28, Right: 28, Bottom: 12}

				if i == 0 {
					in.Top = 22
				}

				return in.Layout(gtx, items[i])
			})
		}), layout.Rigid(rule), layout.Rigid(w.footer))
}

func (w *wizard) header(gtx C) D {
	return (layout.Inset{Top: 17, Bottom: 17, Left: 26, Right: 26}).Layout(gtx, func(gtx C) D {
		platform := map[string]string{"windows": "Windows", "linux": "Linux", "darwin": "macOS"}[runtime.GOOS]
		build := "Zed " + w.Version + "  ·  " + platform

		if w.Version == "" {
			build = ""
		}

		if w.Demo {
			build = "Installer preview"
		}

		return (layout.Flex{Alignment: layout.Middle}).Layout(gtx,
			layout.Rigid(func(gtx C) D {
				n := gtx.Dp(34)
				gtx.Constraints = layout.Exact(image.Pt(n, n))

				return (widget.Image{Src: logo, Fit: widget.Contain}).Layout(gtx)
			}), layout.Rigid(layout.Spacer{Width: 10}.Layout),
			layout.Flexed(1, w.label(18, "Zed Rail", ink, font.SemiBold)),
			layout.Rigid(w.label(12, build, muted, font.Normal)))
	})
}

func (w *wizard) copy() (string, string) {
	switch w.page {
	case checking:
		return "Checking installation", "Reading the editor and comparing it with this release."
	case selecting:
		return "Choose your installation", "Select the installed Zed editor, or paste its full path."
	case working:
		if w.action == install.Restore {
			return "Restoring Zed", "Keep the installer open while the original editor is restored."
		}

		return "Installing the activity bar", "Keep the installer open while the verified editor is installed."
	case finished:
		if w.failure != nil {
			return "Couldn’t finish", w.failure.Error()
		}

		if w.Demo {
			return "Preview complete", "No installation files were changed."
		}

		if w.action == install.Restore {
			return "Original editor restored", "You can reopen Zed."
		}

		return "Activity bar installed", "Reopen Zed to use the activity bar."
	}

	switch w.inspection.State {
	case install.Stock:
		if w.RestoreOnly {
			return "Already restored", "This editor matches the official build. There’s nothing to undo."
		}

		return "Ready to install", "The editor matches this release. Quit Zed before continuing. Rail will keep a verified copy of your original editor."
	case install.Installed:
		return "Activity bar installed", "The patched editor and its original backup both match. Quit Zed before restoring the original."
	case install.Recoverable:
		if w.inspection.Found == "" {
			return "Restore the missing editor", "A verified original backup is available. Restore it to the installation path shown below."
		}

		return "Original backup available", "This editor differs from the official build. Restoring will replace its current contents with the verified backup shown below."
	case install.OtherStock:
		return "Different Zed version", w.inspection.Reason
	case install.Unknown:
		return "Incompatible editor", w.inspection.Reason
	case install.InvalidBackup:
		return "Backup needs attention", w.inspection.Reason
	default:
		return "Couldn’t verify this editor", w.inspection.Reason
	}
}

func (w *wizard) link(button *widget.Clickable, label string) layout.Widget {
	return func(gtx C) D {
		return layout.W.Layout(gtx, func(gtx C) D {
			style := material.Button(w.theme, button, label)
			style.Background = color.NRGBA{}
			style.Color = accent
			style.Font.Weight = font.Medium
			style.TextSize = 13
			style.Inset = layout.Inset{Top: 8, Bottom: 8, Left: 4, Right: 4}

			return style.Layout(gtx)
		})
	}
}

func (w *wizard) card(title, value string) layout.Widget {
	return w.cardWithAction(title, value, nil)
}

func (w *wizard) cardWithAction(title, value string, action layout.Widget) layout.Widget {
	return func(gtx C) D {
		width := gtx.Constraints.Max.X

		return layout.Stack{}.Layout(gtx, layout.Expanded(func(gtx C) D {
			r := clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, gtx.Dp(8))
			paint.FillShape(gtx.Ops, white, r.Op(gtx.Ops))

			return D{Size: gtx.Constraints.Min}
		}), layout.Stacked(func(gtx C) D {
			return (widget.Border{Color: line, Width: 1, CornerRadius: 8}).Layout(gtx, func(gtx C) D {
				dims := layout.UniformInset(14).Layout(gtx, func(gtx C) D {
					content := func(gtx C) D {
						return column(gtx, 5, w.label(12, title, muted, font.Medium), w.label(14, value, ink, font.Normal))
					}

					if action != nil {
						return (layout.Flex{Alignment: layout.Middle}).Layout(gtx, layout.Flexed(1, content), layout.Rigid(layout.Spacer{Width: 10}.Layout), layout.Rigid(action))
					}

					return content(gtx)
				})

				dims.Size.X = width

				return dims
			})
		}))
	}
}

func (w *wizard) body() []layout.Widget {
	title, description := w.copy()
	stage := [...]string{"Installation  /  1 of 3", "Installation  /  1 of 3", "Review  /  2 of 3", "Apply changes  /  3 of 3", "Result  /  3 of 3"}[w.page]

	items := []layout.Widget{func(gtx C) D {
		return column(gtx, 6, w.label(12, stage, accent, font.Medium), w.label(27, title, ink, font.Bold))
	}, w.label(15, description, muted, font.Normal)}

	switch w.page {
	case checking:
		items = append(items, func(gtx C) D {
			n := gtx.Dp(26)
			gtx.Constraints = layout.Exact(image.Pt(n, n))

			return material.Loader(w.theme).Layout(gtx)
		})
	case selecting:
		if w.inspection.Reason != "" {
			items = append(items, w.label(13, w.inspection.Reason, muted, font.Normal))
		}

		items = append(items, func(gtx C) D {
			return (widget.Border{Color: line, Width: 1, CornerRadius: 7}).Layout(gtx, func(gtx C) D {
				return layout.UniformInset(12).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					ed := material.Editor(w.theme, &w.path, "Path to the installed editor")
					ed.TextSize = 15

					return ed.Layout(gtx)
				})
			})
		}, w.button(&w.browse, "Browse…", false))
	case reviewing:
		items = append(items, w.cardWithAction("Installation", w.inspection.Target, w.link(&w.change, "Change…")))

		point := w.inspection.RestorePoint()
		if point.Digest != "" {
			items = append(items, w.card("Restore to Zed "+point.Version, point.Path))

			if len(w.inspection.Choices) > 1 {
				for idx, other := range w.inspection.Choices {
					if idx != w.inspection.Selected {
						items = append(items, w.link(&w.backupChoices[idx], "Use Zed "+other.Version+" backup"))
					}
				}
			}
		}

		if w.inspection.Found != "" {
			items = append(items, w.detailButton("Compatibility details"))

			if w.details {
				i := w.inspection
				items = append(items, w.card("Installed SHA-256", i.Found), w.card("Installer stock SHA-256", i.Original), w.card("Patched SHA-256", i.Patched))

				point := i.RestorePoint()
				if point.Digest != "" {
					items = append(items, w.card("Backup SHA-256", point.Digest))
				}
			}
		}
	case working, finished:
		if w.page == working {
			items = append(items, material.ProgressBar(w.theme, float32(w.percent)/100).Layout)
			stage := "Starting…"

			count := len(w.log)
			if count > 0 {
				stage = w.log[count-1]
			}

			items = append(items, w.label(14, fmt.Sprintf("%d%%  ·  %s", w.percent, stage), ink, font.Medium))
		} else if w.inspection.Target != "" {
			items = append(items, w.card("Installation", w.inspection.Target))
		}

		if len(w.log) > 0 {
			items = append(items, w.detailButton("Activity log"))

			if w.details {
				items = append(items, w.card("Activity log", strings.Join(w.log, "\n")))
			}
		}
	}

	return items
}

func (w *wizard) detailButton(name string) layout.Widget {
	if w.details {
		name = "Hide " + strings.ToLower(name)
	}

	return w.link(&w.disclosure, name)
}

func (w *wizard) footer(gtx C) D {
	return (layout.Inset{Left: 24, Right: 24, Top: 13, Bottom: 13}).Layout(gtx, func(gtx C) D {
		if w.picking {
			gtx = gtx.Disabled()
		}

		var (
			left  string
			right string
		)

		switch w.page {
		case checking:
			left = "Cancel"
		case selecting:
			left = "Cancel"
			right = "Check installation"
		case reviewing:
			left = ""
			right = "Close"

			switch w.inspection.Action(w.RestoreOnly) {
			case install.Apply:
				left = "Cancel"
				right = "Install activity bar"
			case install.Restore:
				left = "Cancel"
				right = "Restore original"
			}
		case working:
			return w.label(13, "Applying changes", muted, font.Medium)(gtx)
		case finished:
			right = "Close"

			if w.failure != nil && w.OpenError == nil {
				left = "Check again"
			} else if w.failure == nil && w.action == install.Restore && !w.RestoreOnly && !w.Demo {
				left = "Review installation"
			}
		}

		var children []layout.FlexChild

		if left != "" {
			children = append(children, layout.Rigid(w.button(&w.secondary, left, false)))
		}

		children = append(children, layout.Flexed(1, func(gtx C) D {
			return D{Size: image.Pt(gtx.Constraints.Max.X, 0)}
		}))

		if right != "" {
			children = append(children, layout.Rigid(w.button(&w.primary, right, true)))
		}

		return (layout.Flex{Alignment: layout.Middle}).Layout(gtx, children...)
	})
}

func rgb(n uint32) color.NRGBA {
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}
}

func loadLogo() paint.ImageOp {
	img, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		panic(err)
	}

	return paint.NewImageOp(img)
}

func newTheme() *material.Theme {
	t := material.NewTheme()
	t.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	t.Fg = ink
	t.Bg = paper
	t.ContrastBg = accent
	t.ContrastFg = white

	return t
}

func column(gtx C, gap unit.Dp, children ...layout.Widget) D {
	items := make([]layout.FlexChild, 0, 2*len(children))

	for i, child := range children {
		if i > 0 {
			items = append(items, layout.Rigid(layout.Spacer{Height: gap}.Layout))
		}

		items = append(items, layout.Rigid(child))
	}

	return (layout.Flex{Axis: layout.Vertical}).Layout(gtx, items...)
}

func rule(gtx C) D {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
	paint.FillShape(gtx.Ops, line, clip.Rect{Max: size}.Op())

	return D{Size: size}
}
