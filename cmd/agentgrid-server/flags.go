package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// envName returns the environment variable that sets a flag.
func envName(flag string) string { return "AGENTGRID_" + strings.ToUpper(flag) }

func envString(name, def string) string {
	if v, ok := os.LookupEnv(envName(name)); ok {
		return v
	}
	return def
}

// newFlagSet returns a flag set whose defaults come from the environment.
func newFlagSet(name string) *flagSet {
	return &flagSet{FlagSet: flag.NewFlagSet(name, flag.ContinueOnError)}
}

type flagSet struct {
	*flag.FlagSet
	errs []error
}

func (f *flagSet) String(name, def, usage string) *string {
	return f.FlagSet.String(name, envString(name, def), usage+" ($"+envName(name)+")")
}

func (f *flagSet) Bool(name string, def bool, usage string) *bool {
	v := def
	if s, ok := os.LookupEnv(envName(name)); ok {
		b, err := strconv.ParseBool(s)
		if err != nil {
			f.errs = append(f.errs, fmt.Errorf("%s: %w", envName(name), err))
		}
		v = b
	}
	return f.FlagSet.Bool(name, v, usage+" ($"+envName(name)+")")
}

func (f *flagSet) Int(name string, def int, usage string) *int {
	v := def
	if s, ok := os.LookupEnv(envName(name)); ok {
		n, err := strconv.Atoi(s)
		if err != nil {
			f.errs = append(f.errs, fmt.Errorf("%s: %w", envName(name), err))
		}
		v = n
	}
	return f.FlagSet.Int(name, v, usage+" ($"+envName(name)+")")
}

func (f *flagSet) Duration(name string, def time.Duration, usage string) *time.Duration {
	v := def
	if s, ok := os.LookupEnv(envName(name)); ok {
		d, err := time.ParseDuration(s)
		if err != nil {
			f.errs = append(f.errs, fmt.Errorf("%s: %w", envName(name), err))
		}
		v = d
	}
	return f.FlagSet.Duration(name, v, usage+" ($"+envName(name)+")")
}

// parse parses args and reports invalid environment values.
func (f *flagSet) parse(args []string) error {
	if err := f.Parse(args); err != nil {
		return err
	}
	if len(f.errs) > 0 {
		return f.errs[0]
	}
	if f.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(f.Args(), " "))
	}
	return nil
}
