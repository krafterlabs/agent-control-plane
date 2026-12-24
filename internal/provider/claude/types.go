package claude

type Spec = struct {
	Model, Effort, Access, Prompt, Primer, Session string
	Resume                                         bool
}
