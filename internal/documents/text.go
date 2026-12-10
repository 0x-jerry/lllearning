// The text viewer: a code editor per document, with the language chosen from
// the extension. Only a buffer edit marks it dirty; saving writes it back.
package documents

import (
	"fmt"
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"llearning/internal/docutil"
	"llearning/internal/workspace"
)

// textScore is high enough that nothing claims a text file by accident, low
// enough that every specific viewer beats it.
const textScore uint8 = 10

// TextProvider opens code and plain text.
type TextProvider struct{}

func (TextProvider) ID() string    { return "text" }
func (TextProvider) Title() string { return "Text" }

func (TextProvider) Score(_ string, s docutil.Sniff) (uint8, bool) {
	// Binary and oversized files are refused here; the refused viewer claims
	// them and explains why.
	if _, refused := docutil.TextRefusal(s); refused {
		return 0, false
	}
	return textScore, true
}

func (TextProvider) Open(ctx OpenContext) Content {
	text := ""
	if data, err := os.ReadFile(ctx.Path); err == nil {
		text = string(data)
	}
	lang := docutil.LanguageFor(ctx.Sniff.Ext)
	st := newEditorState(text, lang, true)
	c := &textController{path: ctx.Path, language: lang, st: st, save: ctx.SaveRequested}
	return Content{View: c.view, Ctrl: c}
}

// newEditorState builds an editor over text with a language and optional
// line numbers.
func newEditorState(text, language string, lineNumbers bool) *editor.State {
	buf := editor.NewBuffer(text)
	if l := editor.LanguageNamed(language); l != nil {
		buf.SetLanguage(l)
	}
	st := &editor.State{Buffer: buf}
	if lineNumbers {
		st.LineNumbers = editor.LineNumbersOn
	}
	return st
}

// textController drives the text viewer.
type textController struct {
	path      string
	language  string
	st        *editor.State
	save      func()
	dirty     bool
	stale     bool
	wrap      bool
	autoFocus bool
}

func (c *textController) IsDirty() bool { return c.dirty }

func (c *textController) Save() error {
	if err := os.WriteFile(c.path, []byte(c.st.Buffer.String()), 0o644); err != nil {
		return fmt.Errorf("could not save %s: %w", c.path, err)
	}
	c.st.Buffer.MarkSaved()
	c.dirty, c.stale = false, false
	return nil
}

func (c *textController) Focus()        { c.autoFocus = true }
func (c *textController) IsStale() bool { return c.stale }

func (c *textController) MarkStale() { c.stale = true }

func (c *textController) ReloadFromDisk() {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	c.dirty, c.stale = false, false
	text := string(data)
	// The watcher reports our own save as a change; resetting the buffer to its
	// own text would drop the caret and the scroll on every save.
	if c.st.Buffer.String() == text {
		return
	}
	c.st.Buffer.Set(text)
}

func (c *textController) ViewState() ([]byte, bool) {
	pos := c.st.CursorPos()
	state := fmt.Sprintf(`{"wrap":%t,"cursor":{"line":%d,"col":%d}}`, c.wrap, pos.Line, pos.Col)
	return []byte(state), true
}

func (c *textController) RestoreViewState(state []byte) {
	var s struct {
		Wrap   *bool `json:"wrap"`
		Cursor *struct {
			Line, Col int
		} `json:"cursor"`
	}
	if !decodeState(state, &s) {
		return
	}
	if s.Wrap != nil {
		c.wrap = *s.Wrap
		c.st.SoftWrap = c.wrap
	}
	if s.Cursor != nil {
		c.st.GoTo(editor.Pos{Line: s.Cursor.Line, Col: s.Cursor.Col})
	}
}

func (c *textController) Outline() ([]docutil.OutlineEntry, bool) { return nil, false }

func (c *textController) GotoLine(line uint32) {
	c.st.GoTo(editor.Pos{Line: int(line) - 1})
}

func (c *textController) Language() string { return docutil.LanguageLabel(c.language) }

func (c *textController) Cursor() (int, int, bool) {
	pos := c.st.CursorPos()
	return pos.Line + 1, pos.Col + 1, true
}

func (c *textController) toggleWrap() {
	c.wrap = !c.wrap
	c.st.SoftWrap = c.wrap
	if c.save != nil {
		c.save()
	}
}

func (c *textController) view(ctx *ui.Context) ui.Element {
	// The buffer is edited in place; a change marks it dirty. Comparing the
	// modified flag each frame is the cheapest correct signal.
	if c.st.Buffer.Modified() {
		c.dirty = true
	}
	t := ctx.Theme()
	return ui.Column(ctx).Fill().Children(func() {
		if c.stale {
			ui.Row(ctx).Padding(t.Space(2), t.Space(2)).Gap(t.Space(2)).
				Background(t.Warning).TextColor(t.InverseText).
				Children(func() {
					ui.Text(ctx, fmt.Sprintf("%s changed on disk.", workspace.FileNameOf(c.path))).FontSize(12).Grow(1)
					ui.Button(ctx, "Reload").OnClick(c.ReloadFromDisk)
				})
		}
		view := editor.View(ctx, c.st).Grow(1)
		if c.autoFocus {
			view.AutoFocus()
			c.autoFocus = false
		}
		statusBar(ctx, c.Language(), c.st.Buffer.String(), c.Cursor, c.wrap, c.toggleWrap)
	})
}
