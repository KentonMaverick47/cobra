package cobra

import (
	"context"
	"reflect"

	"github.com/spf13/pflag"
)

// Execute executes the command.
func (c *Command) Execute() error {
	_, err := c.ExecuteC()
	return err
}

// ExecuteContext executes the command with a given context.
func (c *Command) ExecuteContext(ctx context.Context) error {
	_, err := c.ExecuteContextC(ctx)
	return err
}

// ExecuteContextC executes the command with a given context and returns the executed command.
func (c *Command) ExecuteContextC(ctx context.Context) (*Command, error) {
	c.ResetFlags()
	c.SetContext(ctx)
	return c.ExecuteC()
}

// ExecuteC executes the command and returns the executed command.
func (c *Command) ExecuteC() (*Command, error) {
	c.ResetFlags()
	
	// Parse args if args are set
	var err error
	if c.args == nil {
		c.args = []string{}
	}
	
	// Execute Run if present
	if c.Run != nil {
		c.Run(c, c.args)
	} else if c.RunE != nil {
		err = c.RunE(c, c.args)
	}
	return c, err
}

// ResetFlags resets all flags (both local and persistent) of a command and its subcommands back to their default values.
func (c *Command) ResetFlags() {
	if c.flags != nil {
		c.flags.VisitAll(func(f *pflag.Flag) {
			v := reflect.ValueOf(f.Value)
			if v.Kind() == reflect.Ptr {
				v = v.Elem()
			}
			if v.Kind() == reflect.Struct {
				changedField := v.FieldByName("changed")
				if changedField.IsValid() && changedField.CanSet() && changedField.Kind() == reflect.Bool {
					changedField.SetBool(false)
				}
			}
			f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}
	if c.persistentFlags != nil {
		c.persistentFlags.VisitAll(func(f *pflag.Flag) {
			v := reflect.ValueOf(f.Value)
			if v.Kind() == reflect.Ptr {
				v = v.Elem()
			}
			if v.Kind() == reflect.Struct {
				changedField := v.FieldByName("changed")
				if changedField.IsValid() && changedField.CanSet() && changedField.Kind() == reflect.Bool {
					changedField.SetBool(false)
				}
			}
			f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}
	for _, cmd := range c.Commands() {
		cmd.ResetFlags()
	}
}
