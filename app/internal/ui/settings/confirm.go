package settings

import (
	"github.com/egoist/mygo/ui"

	"tomoru/internal/ui/kit"
	"tomoru/locales"
)

type confirmEdit struct {
	open             bool
	question, detail string
	action           string
	kind             kit.Kind
	do               func(c *ui.Context)
}

func (s *Settings) ask(question, detail string, do func(c *ui.Context)) {
	s.askKind(question, detail, locales.Delete(), kit.Danger, do)
}

func (s *Settings) askKind(question, detail, action string, kind kit.Kind, do func(c *ui.Context)) {
	s.confirm = confirmEdit{open: true, question: question, detail: detail, action: action, kind: kind, do: do}
}

func (s *Settings) confirmDialog(c *ui.Context) {
	d := &s.confirm
	if !d.open {
		return
	}
	chosen := false
	if d.kind == kit.Danger {
		chosen = kit.Confirm(c, &d.open, d.question, d.detail, d.action)
	} else {
		chosen = kit.ConfirmKind(c, &d.open, d.question, d.detail, d.action, d.kind)
	}
	if chosen {
		d.do(c)
	}
}
