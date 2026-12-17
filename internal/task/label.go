package task

func (t Ticket) Label() string {
	switch {
	case t.Brief.Name != "":
		return t.Brief.Name
	case t.Brief.Role != "":
		return t.Brief.Role
	}
	return t.ID
}
