package task

import "path/filepath"

func BriefFile(dir, ticketID string) string { return filepath.Join(dir, ticketID+".md") }
