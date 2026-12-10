// The status bar an editor viewer draws: the language on the left; the caret,
// line and character counts, and the wrap and layout switches on the right. The
// counts come from the buffer each frame, so they cannot drift.
package documents

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"llearning/internal/docutil"
	"llearning/internal/icons"
)

// statusBar draws the editor status bar. cursor is 1-based; wrapOn is the
// current soft-wrap state; onToggleWrap flips it.
func statusBar(ctx *ui.Context, language, text string, cursor func() (int, int, bool), wrapOn bool, onToggleWrap func()) {
	t := ctx.Theme()
	ui.Row(ctx).Padding(t.Space(1.5), t.Space(3)).Gap(t.Space(3)).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).AlignItems(ui.Center).
		Children(func() {
			ui.Text(ctx, language).FontSize(12).TextColor(t.Text)
			ui.Box(ctx).Grow(1)
			if line, col, ok := cursor(); ok {
				ui.Text(ctx, fmt.Sprintf("Ln %d, Col %d", line, col)).FontSize(12).TextColor(t.TextMuted)
			}
			ui.Text(ctx, docutil.CountLabel(docutil.LineCount(text), "line")).FontSize(12).TextColor(t.TextMuted)
			ui.Text(ctx, docutil.CountLabel(docutil.CharacterCount(text), "character")).FontSize(12).TextColor(t.TextMuted)
			wrap := ui.Box(ctx).Size(22, 22).Center().Tooltip("Line wrap")
			if wrapOn {
				wrap.TextColor(t.Text)
			} else {
				wrap.Opacity(0.5)
			}
			if wrap.Clicked() {
				onToggleWrap()
			}
			wrap.Children(func() { ui.Icon(ctx, icons.WrapText).FontSize(14) })
		})
}
