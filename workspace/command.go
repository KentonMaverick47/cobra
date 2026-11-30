// ExecuteC executes the command.
func (c *Command) ExecuteC() (cmd *Command, err error) {
	// If the root command has been "execute"d before, then we want to
	// reset the parse state.
	c.ResetFlags()

	// ...