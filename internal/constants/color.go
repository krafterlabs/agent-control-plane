package constants

import "acp/internal/types"

const (
	COLOR_RUN   = "RUN"
	COLOR_WAIT  = "WAIT"
	COLOR_FAIL  = "FAIL"
	COLOR_STALE = "STALE"
)

var STATE_LABELS = map[string]types.StateLabel{
	"running":   {Word: "RUN", Token: COLOR_RUN},
	"closed":    {Word: "DONE", Token: "DONE"},
	"queued":    {Word: "WAIT", Token: COLOR_WAIT},
	"reserved":  {Word: "WAIT", Token: COLOR_WAIT},
	"reported":  {Word: "READY", Token: "READY"},
	"blocked":   {Word: "HOLD", Token: "HOLD"},
	"uncertain": {Word: "HOLD", Token: "HOLD"},
	"failed":    {Word: "FAIL", Token: COLOR_FAIL},
	"dropped":   {Word: "DROP", Token: "DROP"},
	"stale":     {Word: "STALE", Token: COLOR_STALE},
}

var STATE_COLORS = map[string]types.ColorPair{
	COLOR_RUN:   {Dark: "134;239;172", Light: "22;101;52"},
	"DONE":      {Dark: "94;234;212", Light: "17;94;89"},
	COLOR_WAIT:  {Dark: "253;230;138", Light: "133;77;14"},
	"HOLD":      {Dark: "253;186;116", Light: "154;52;18"},
	COLOR_FAIL:  {Dark: "253;164;175", Light: "159;18;57"},
	"DROP":      {Dark: "168;162;158", Light: "87;83;78"},
	"READY":     {Dark: "240;171;252", Light: "162;28;175"},
	COLOR_STALE: {Dark: "203;213;225", Light: "71;85;105"},
}
