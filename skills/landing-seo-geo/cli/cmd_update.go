package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/diegoclair/harness/pkg/release"
)

const (
	releaseRepo      = "diegoclair/harness"
	releaseTagPrefix = "seo-v"
	installShURL     = "https://raw.githubusercontent.com/diegoclair/harness/main/skills/landing-seo-geo/install/install.sh"
	installPS1URL    = "https://raw.githubusercontent.com/diegoclair/harness/main/skills/landing-seo-geo/install/install.ps1"
)

// exitUpdateAvailable lets scripts tell "needs upgrade" from "all good" without parsing output.
const exitUpdateAvailable = 10

func init() {
	register(command{
		name:    "update",
		usage:   "[--check]",
		summary: "install the latest seo-geo release; --check only reports whether one exists (exit 10)",
		run:     runUpdate,
	})
}

func runUpdate(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	checkOnly := fs.Bool("check", false, "only report whether an update is available")
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usagef("unexpected argument %q", positional[0])
	}

	latest, err := release.FindLatestByPrefix(releaseRepo, releaseTagPrefix, inv.http)
	if err != nil {
		return fmt.Errorf("resolve the latest release: %w", err)
	}
	if release.NormalizeVersion(version) == release.NormalizeVersion(latest) {
		fmt.Fprintf(inv.out, "seo-geo is up to date (%s).\n", version)
		return nil
	}
	if *checkOnly {
		fmt.Fprintf(inv.out, "current: %s\nlatest:  %s\nrun: seo-geo update\n", version, latest)
		return exitCodeError{code: exitUpdateAvailable, msg: "an update is available"}
	}

	fmt.Fprintf(inv.out, "Updating seo-geo: %s -> %s ...\n", version, latest)
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Windows will not overwrite a running executable; moving it aside lets the installer write the new one.
		if exe, err := os.Executable(); err == nil {
			_ = os.Rename(exe, exe+".old")
		}
		cmd = exec.CommandContext(inv.ctx, "powershell", "-NoProfile", "-Command", fmt.Sprintf("iwr -useb %s | iex", installPS1URL))
	} else {
		cmd = exec.CommandContext(inv.ctx, "sh", "-c", fmt.Sprintf("curl -fsSL %s | sh", installShURL))
	}
	cmd.Stdout, cmd.Stderr, cmd.Stdin = inv.out, inv.errOut, os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("installer failed: %w", err)
	}
	return nil
}
