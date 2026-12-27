package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/alx-chuong/mcpstet/internal/baseline"
	"github.com/alx-chuong/mcpstet/internal/remote"
)

// input is the parsed command line of one command.
type input struct {
	file   string
	server string
	dir    string
	json   bool
	// terminal keeps the review out of the browser.
	terminal bool
	// noCheck leaves the model out of an audit.
	noCheck bool
	// command starts the server to audit, and address is where it is. Both are
	// empty for a file.
	command []string
	address string
	// timeout is how many seconds a server may take.
	timeout int
}

// reads reports whether a command only reads, so it can take --json and
// standard input.
func reads(command string) bool {
	return command == "verify" || command == "diff" || command == "audit"
}

// parse accepts flags before and after the file. The flag package stops at the
// first positional argument, so it runs again on what follows.
func parse(command string, args []string) (input, error) {
	var in input
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&in.server, "name", "", "")
	flags.StringVar(&in.dir, "dir", ".", "")
	if reads(command) {
		flags.BoolVar(&in.json, "json", false, "")
	} else {
		flags.BoolVar(&in.terminal, "terminal", false, "")
	}

	known := []string{"name", "dir"}
	if reads(command) {
		known = append(known, "json")
	} else {
		known = append(known, "terminal")
	}
	if command == "audit" {
		flags.BoolVar(&in.noCheck, "no-check", false, "")
		flags.IntVar(&in.timeout, "timeout", defaultTimeout, "")
		known = append(known, "no-check", "timeout")
		if i := slices.Index(args, "--"); i >= 0 {
			if args, in.command = args[:i], args[i+1:]; len(in.command) == 0 {
				return in, errors.New("a command must follow --: mcpstet audit -- <command>")
			}
		}
	}
	var files []string
	for {
		if err := flags.Parse(args); err != nil {
			return in, flagError(command, known, err)
		}
		if flags.NArg() == 0 {
			break
		}
		files = append(files, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if command == "audit" {
		return in, in.audit(files)
	}
	switch {
	case len(files) == 0:
		return in, fmt.Errorf("%s needs an export file: mcpstet %s <export.json> --name <server>", command, command)
	case len(files) > 1:
		return in, fmt.Errorf("%s takes one export file, got %d", command, len(files))
	case in.server == "":
		return in, fmt.Errorf("--name is required: it names the server and selects .mcpstet/<name>.json")
	case files[0] == "-" && !reads(command):
		return in, fmt.Errorf("%s needs a file, because the terminal is used to confirm", command)
	}
	in.file = files[0]
	return in, baseline.CheckName(in.server)
}

// audit takes what to audit: a file, a web address or a command.
func (in *input) audit(files []string) error {
	what := len(files)
	if in.command != nil {
		what++
	}
	switch {
	case what == 0:
		return errors.New("audit needs a server: mcpstet audit <https address>, mcpstet audit -- <command>, or mcpstet audit <export.json>")
	case what > 1 && in.command != nil:
		return errors.New("audit takes one server; put its whole command after --")
	case what > 1:
		return fmt.Errorf("audit takes one server, got %d; put -- before a command", what)
	case in.timeout < 1 || in.timeout > 3600:
		return errors.New("--timeout must be between 1 and 3600 seconds")
	case in.server == "" && in.dir != ".":
		return errors.New("--dir needs --name with audit: they say where the audit is saved")
	}
	if len(files) == 1 {
		if remote.Is(files[0]) {
			in.address = files[0]
		} else {
			in.file = files[0]
		}
	}
	if in.server == "" {
		return nil
	}
	return baseline.CheckName(in.server)
}

// flagError rewrites an error of the flag package in this tool's terms, and
// suggests one of the known options for a misspelled one. The
// flag package has no error types, so it matches the messages it has used
// since Go 1.0.
func flagError(command string, known []string, err error) error {
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: -"); ok {
		return unknownFlag(command, known, name)
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: -"); ok {
		return fmt.Errorf("--%s needs a value", name)
	}
	if strings.HasPrefix(msg, "invalid boolean value") && strings.Contains(msg, " for -json") {
		return errors.New("--json takes no value")
	}
	return fmt.Errorf("%s; run %s", msg, helpFor(command))
}

func unknownFlag(command string, known []string, name string) error {
	switch {
	case name == "terminal":
		return errors.New("--terminal works only with snapshot, approve, guard on and guard review")
	case name == "json":
		return errors.New("--json works only with verify, diff, audit and guard status")
	case !reads(command) && (name == "yes" || name == "y" || name == "force" || name == "f"):
		return fmt.Errorf("--%s does not exist: %s always asks a person to confirm", name, command)
	}
	for _, k := range known {
		if distance(name, k) <= 2 {
			return fmt.Errorf("unknown option --%s; did you mean --%s?", name, k)
		}
	}
	return fmt.Errorf("unknown option --%s; run %s", name, helpFor(command))
}

func helpFor(command string) string {
	if strings.HasPrefix(command, "guard ") {
		return "mcpstet guard --help"
	}
	return "mcpstet --help"
}

// distance is the edit distance between two short strings, counting a swap of
// neighbors as one edit.
func distance(a, b string) int {
	if len(a) > 32 || len(b) > 32 {
		return len(a) + len(b)
	}
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}
