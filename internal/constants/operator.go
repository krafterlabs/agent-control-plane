package constants

import "errors"

const (
	OPERATOR_OWNER        = "operator"
	OPERATOR_EVENT_PREFIX = "operator-"
	OPERATOR_FLAG_HELP    = "act as the operator (from acp dashboard --actions)"
)

var ERR_OPERATOR_DASHBOARD = errors.New("this operator action only runs from acp dashboard --actions")
