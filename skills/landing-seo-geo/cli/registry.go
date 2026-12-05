package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// command is one leaf of the CLI; each command file registers its own from init,
// so adding a command never edits main.go.
type command struct {
	name    string
	usage   string
	summary string
	run     func(inv *invocation, args []string) error
}

var commands = map[string]command{}

func register(c command) {
	if _, taken := commands[c.name]; taken {
		panic("seo-geo: command registered twice: " + c.name)
	}
	commands[c.name] = c
}

type invocation struct {
	ctx          context.Context
	cfg          Config
	http         *http.Client
	in           io.Reader
	out          io.Writer
	errOut       io.Writer
	json         bool
	cmd          command
	siteFromFlag string
}

func (inv *invocation) newFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet(inv.cmd.name, flag.ContinueOnError)
	fs.SetOutput(inv.errOut)
	fs.Usage = func() {
		fmt.Fprintf(inv.errOut, "usage: seo-geo %s %s\n  %s\n", inv.cmd.name, inv.cmd.usage, inv.cmd.summary)
		fs.PrintDefaults()
	}
	return fs
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

// parseArgs exists because flag.Parse stops at the first positional argument.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usageError{err.Error()}
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func (inv *invocation) requireSite() (string, error) {
	if inv.cfg.Site == "" {
		return "", usagef("no site: pass --site or run `seo-geo setup --site URL`")
	}
	return inv.cfg.Site, nil
}

func parseAbsoluteURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, usagef("%q is not an absolute http(s) URL", raw)
	}
	return u, nil
}
