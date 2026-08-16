package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/devlabs/pcopy/internal/copytree"
)

var version = "dev"

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("pcopy", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var excludes stringList
	dryRun := flags.Bool("dry-run", false, "show what would be copied without writing files")
	verbose := flags.Bool("verbose", false, "print every copied and skipped path")
	overwrite := flags.Bool("overwrite", false, "replace files that already exist")
	noDefaults := flags.Bool("no-defaults", false, "disable built-in exclusions")
	ignoreFile := flags.String("ignore-file", ".pcopyignore", "ignore file relative to source (empty disables it)")
	showVersion := flags.Bool("version", false, "print version and exit")
	progress := flags.Bool("progress", isTerminal(stderr), "show copy progress (use --progress=false to disable)")
	external := flags.Bool("external", false, "select a mounted external drive and target folder")
	flags.Var(&excludes, "exclude", "exclude a glob pattern (repeatable)")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "pcopy %s\n\nCopy a project without generated or runtime files.\n\n", version)
		fmt.Fprintln(stderr, "Usage: pcopy [options] <source> <destination>")
		fmt.Fprintln(stderr, "       pcopy --external [options] <source>")
		fmt.Fprintln(stderr, "\nOptions:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}
	expectedArgs := 2
	if *external {
		expectedArgs = 1
	}
	if flags.NArg() != expectedArgs {
		flags.Usage()
		return 2
	}
	source, destination := flags.Arg(0), ""
	if *external {
		var err error
		destination, err = selectExternalDestination(source, stdin, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "pcopy: %v\n", err)
			return 1
		}
	} else {
		destination = flags.Arg(1)
	}

	started := time.Now()
	options := copytree.Options{
		DryRun:      *dryRun,
		Verbose:     *verbose,
		Overwrite:   *overwrite,
		UseDefaults: !*noDefaults,
		IgnoreFile:  *ignoreFile,
		Excludes:    excludes,
		Output:      stdout,
	}
	if *progress && !*verbose {
		reporter := newProgressReporter(stderr, isTerminal(stderr))
		options.Progress = reporter.update
	}
	stats, err := copytree.Copy(source, destination, options)
	if err != nil {
		fmt.Fprintf(stderr, "pcopy: %v\n", err)
		return 1
	}
	action := "copied"
	if *dryRun {
		action = "would copy"
	}
	fmt.Fprintf(stdout, "%s %d files, %d directories, %s in %s; skipped %d\n",
		action, stats.Files, stats.Directories, formatBytes(stats.Bytes), formatDuration(time.Since(started)), stats.Skipped)
	return 0
}

func isTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func formatDuration(duration time.Duration) string {
	if duration < time.Millisecond {
		return "<1ms"
	}
	if duration < time.Second {
		return fmt.Sprintf("%dms", duration.Milliseconds())
	}
	return duration.Round(100 * time.Millisecond).String()
}

func formatBytes(size int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	value := float64(size)
	unit := 0
	for value >= 1000 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", size, units[unit])
	}
	return fmt.Sprintf("%.1f %s", value, units[unit])
}
