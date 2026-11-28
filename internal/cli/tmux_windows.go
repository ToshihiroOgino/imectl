package cli

type tmuxCommands struct {
	Watch watchCmd `cmd:"" help:"Stay resident, keep the psmux user option @imectl updated in every session, and switch to alphanumeric input during the prefix."`
}
