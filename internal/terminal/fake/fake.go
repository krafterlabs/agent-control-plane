package fake

import (
	"context"
	"fmt"

	"acp/internal/terminal"
)

func New() *Host { return &Host{panes: map[string]*pane{}} }

func (f *Host) Name() string { return "fake" }

func (f *Host) Launch(_ context.Context, s terminal.LaunchSpec) (terminal.Handle, error) {
	if f.LaunchErr != nil {
		if err := f.LaunchErr(s); err != nil {
			return terminal.Handle{}, err
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	f.Launches++
	loc := fmt.Sprintf("%%%d", f.n)
	if f.ReuseLocator != "" {
		loc, f.ReuseLocator = f.ReuseLocator, ""
	}
	h := terminal.Handle{Locator: loc, Birth: fmt.Sprintf("birth-%d", f.n), AttemptID: s.AttemptID}
	f.panes[loc] = &pane{h: h, alive: true}
	if f.UncertainAfterLaunch {
		return terminal.Handle{}, terminal.ErrUncertain
	}
	return h, nil
}

func (f *Host) Inventory(context.Context) ([]terminal.Observation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []terminal.Observation
	for _, p := range f.panes {
		out = append(out, terminal.Observation{Handle: p.h, Alive: p.alive})
	}
	return out, nil
}

func (f *Host) Read(_ context.Context, h terminal.Handle, _ int) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, err := f.check(h)
	if err != nil {
		return "", err
	}
	return p.output, nil
}

func (f *Host) Send(_ context.Context, h terminal.Handle, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, err := f.check(h)
	if err != nil {
		return err
	}
	p.output += text
	return nil
}

func (f *Host) Kill(_ context.Context, h terminal.Handle) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.KillErr != nil {
		return f.KillErr
	}
	p, err := f.check(h)
	if err != nil {
		return err
	}
	p.alive = false
	return nil
}

func (f *Host) Die(locator string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p := f.panes[locator]; p != nil {
		p.alive = false
	}
}

func (f *Host) Replace(locator string) terminal.Handle {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	h := terminal.Handle{Locator: locator, Birth: fmt.Sprintf("birth-%d", f.n), AttemptID: "other"}
	f.panes[locator] = &pane{h: h, alive: true}
	return h
}

func (f *Host) check(h terminal.Handle) (*pane, error) {
	p, ok := f.panes[h.Locator]
	if !ok || !p.alive {
		return nil, terminal.ErrGone
	}
	if p.h.Birth != h.Birth || p.h.AttemptID != h.AttemptID {
		return nil, terminal.ErrIdentity
	}
	return p, nil
}
