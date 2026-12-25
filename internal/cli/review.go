package cli

import (
	"context"
	"fmt"
	"unicode/utf8"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func reviewBrief(ctx context.Context, a *app.App, br *task.Brief, target task.Ticket) error {
	report := ""
	if err := a.Store.View(ctx, func(tx *store.Tx) error {
		events, err := tx.Events(target.ID)
		for _, e := range events {
			if e.Kind == "report" {
				report = e.Detail
			}
		}
		return err
	}); err != nil {
		return err
	}
	extra := br.Text
	br.Text = fmt.Sprintf(constants.REVIEW_BRIEF_FMT, target.Brief.Name, target.Brief.Role, clip(target.Brief.Text), clip(report))
	if extra != "" {
		br.Text += fmt.Sprintf(constants.REVIEW_EXTRA_FMT, extra)
	}
	if br.Name == "" {
		br.Name = constants.REVIEW_NAME_PREFIX + target.Brief.Name
	}
	br.CWD = target.Brief.CWD
	if br.Goal == "" {
		br.Goal = target.Brief.Goal
	}
	br.Scope = task.Scope{Paths: []string{}}
	return nil
}

func clip(s string) string {
	if len(s) <= constants.REVIEW_QUOTE_BYTES {
		return s
	}
	n := constants.REVIEW_QUOTE_BYTES
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
