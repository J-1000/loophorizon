package cli

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

const appName = "loophorizon"

// Version is set at build time via -ldflags.
var Version = "dev"

func Run(args []string) int {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if len(args) == 0 {
		printRootUsage(os.Stdout)
		return 0
	}

	switch args[0] {
	case "run":
		return runCommand(args[1:])
	case "report":
		return reportCommand(args[1:])
	case "version":
		fmt.Fprintln(os.Stdout, Version)
		return 0
	case "help", "-h", "--help":
		printRootUsage(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
		printRootUsage(os.Stderr)
		return 2
	}
}

func runCommand(args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	fs.Usage = func() {
		fmt.Fprintf(os.Stdout, "Usage: %s run [flags]\n\n", appName)
		fmt.Fprintln(os.Stdout, "Execute the optimization workflow (scaffold only).")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Flags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "run does not accept positional arguments")
		return 2
	}

	slog.Info("run command scaffold initialized")
	return 0
}

func reportCommand(args []string) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	fs.Usage = func() {
		fmt.Fprintf(os.Stdout, "Usage: %s report [flags]\n\n", appName)
		fmt.Fprintln(os.Stdout, "Generate report output (not implemented yet).")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Flags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "report does not accept positional arguments")
		return 2
	}

	slog.Info("report command scaffold initialized")
	return 0
}

func printRootUsage(w *os.File) {
	fmt.Fprintf(w, "Usage: %s <command> [flags]\n\n", appName)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  run      Execute optimization workflow")
	fmt.Fprintln(w, "  report   Generate reports")
	fmt.Fprintln(w, "  version  Print CLI version")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Run '%s <command> --help' for command details.\n", appName)
}
