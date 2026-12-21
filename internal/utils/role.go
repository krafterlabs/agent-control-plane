package utils

import "acp/internal/constants"

func SessionRole(role string) string {
	if canonical, ok := constants.SESSION_ROLE_ALIASES[role]; ok {
		return canonical
	}
	return role
}
