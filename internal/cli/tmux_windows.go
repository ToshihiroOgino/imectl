package cli

type tmuxCommands struct {
	Watch watchCmd `cmd:"" help:"Stay resident and keep the psmux user option @imectl updated in every session."`
}
