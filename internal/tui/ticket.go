package tui

func (t Ticket) Label() string {
	switch {
	case t.Name != "":
		return t.Name
	case t.Role != "":
		return t.Role
	}
	return t.ID
}
