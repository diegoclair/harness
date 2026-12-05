// seo-geo acts on search engines through their official APIs with the user's own
// credentials: submit URLs and sitemaps, read index state, queries and page speed.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"time"
)

// version is injected at build time with -ldflags "-X main.version=...".
var version = "v0.2.1"

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], &http.Client{Timeout: 60 * time.Second}, os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, hc *http.Client, stdin io.Reader, stdout, stderr io.Writer) int {
	args, globals, err := takeGlobalFlags(args)
	if err != nil {
		fmt.Fprintln(stderr, "seo-geo:", err)
		return exitUsage
	}
	if code, answered := answerHelpOrVersion(args, stdout, stderr); answered {
		return code
	}
	cmd, rest, ok := findCommand(args)
	if !ok {
		fmt.Fprintf(stderr, "seo-geo: unknown command %q\n\n", strings.Join(args, " "))
		printHelp(stderr)
		return exitUsage
	}

	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(stderr, "seo-geo:", err)
		return exitFailure
	}
	if globals.site != "" {
		cfg.Site = globals.site
	}
	inv := &invocation{ctx: ctx, cfg: cfg, http: hc, in: stdin, out: stdout, errOut: stderr, json: globals.json, cmd: cmd, siteFromFlag: globals.site}

	err = cmd.run(inv, rest)
	var usage usageError
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, flag.ErrHelp):
		return exitOK
	case errors.As(err, &usage):
		fmt.Fprintln(stderr, "seo-geo:", err)
		inv.newFlagSet().Usage()
		return exitUsage
	default:
		fmt.Fprintln(stderr, "seo-geo:", err)
		var exit exitCodeError
		if errors.As(err, &exit) {
			return exit.code
		}
		return exitFailure
	}
}

func answerHelpOrVersion(args []string, stdout, stderr io.Writer) (int, bool) {
	if len(args) == 0 {
		printHelp(stderr)
		return exitUsage, true
	}
	switch args[0] {
	case "-h", "--help", "help":
		printHelp(stdout)
		return exitOK, true
	case "-v", "--version":
		fmt.Fprintln(stdout, "seo-geo", version)
		return exitOK, true
	}
	return 0, false
}

// exitCodeError lets a command end with a code of its own meaning, such as "update available".
type exitCodeError struct {
	code int
	msg  string
}

func (e exitCodeError) Error() string { return e.msg }

type globalFlags struct {
	json bool
	site string
}

func takeGlobalFlags(args []string) ([]string, globalFlags, error) {
	var g globalFlags
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			g.json = true
		case a == "--site":
			if i+1 >= len(args) {
				return nil, g, usagef("flag --site needs a URL")
			}
			g.site = args[i+1]
			i++
		case strings.HasPrefix(a, "--site="):
			g.site = strings.TrimPrefix(a, "--site=")
		default:
			rest = append(rest, a)
		}
	}
	return rest, g, nil
}

func findCommand(args []string) (command, []string, bool) {
	for words := len(args); words > 0; words-- {
		if c, ok := commands[strings.Join(args[:words], " ")]; ok {
			return c, args[words:], true
		}
	}
	return command{}, nil, false
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "seo-geo — search engines through their official APIs, with your own credentials.")
	fmt.Fprintln(w, "\nUSAGE:")
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		c := commands[name]
		fmt.Fprintf(w, "  seo-geo %s %s\n      %s\n", c.name, c.usage, c.summary)
	}
	fmt.Fprintln(w, "\nGLOBAL FLAGS:")
	fmt.Fprintln(w, "  --json         JSON instead of TSV")
	fmt.Fprintln(w, "  --site URL     the site to act on (default: SEO_GEO_SITE or the credentials file)")
	fmt.Fprintln(w, "\nCREDENTIALS:")
	fmt.Fprintln(w, "  ~/.config/seo-geo/credentials, written by `seo-geo setup`. Each of these set in the")
	fmt.Fprintln(w, "  environment overrides the file:")
	for _, k := range configKeys {
		fmt.Fprintf(w, "    %s\n", k.name)
	}
}
