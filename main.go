package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"xxd/xxd"

	"github.com/urfave/cli/v3"
)

var Version = "dev"

func main() {
	cmd := &cli.Command{
		Name:  "xxd",
		Usage: "make a hex dump or do the reverse.",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "autoskip", Aliases: []string{"a"}, Usage: "Toggle autoskip: A single '*' replaces NUL-lines. Default off."},
			&cli.BoolFlag{Name: "bits", Aliases: []string{"b"}, Usage: "Switch to bits (binary digits) dump, rather than hex dump."},
			&cli.StringFlag{Name: "cols", Aliases: []string{"c"}, Usage: "Format <cols> octets per line."},
			&cli.BoolFlag{Name: "EBCDIC", Aliases: []string{"E"}, Usage: "Change the character encoding in the righthand column from ASCII to EBCDIC."},
			&cli.StringFlag{Name: "groupsize", Aliases: []string{"g"}, Usage: "Separate the output of every <bytes> bytes by a whitespace."},
			&cli.BoolFlag{Name: "include", Aliases: []string{"i"}, Usage: "Output in C include file style."},
			&cli.StringFlag{Name: "len", Aliases: []string{"l"}, Usage: "Stop after writing <len> octets."},
			&cli.StringFlag{Name: "name", Aliases: []string{"n"}, Usage: "Override the variable name output when -i is used."},
			&cli.StringFlag{Name: "offset", Aliases: []string{"o"}, Usage: "Add <offset> to the displayed file position."},
			&cli.BoolFlag{Name: "plain", Aliases: []string{"p", "ps", "postscript"}, Usage: "Output in PostScript continuous hex dump style. Also known as plain hex dump style."},
			&cli.BoolFlag{Name: "revert", Aliases: []string{"r"}, Usage: "Reverse operation: convert (or patch) hex dump into binary."},
			&cli.StringFlag{Name: "seek", Aliases: []string{"seek-offset"}, Usage: "When used after -r: revert with <offset> added to file positions."},
			&cli.StringFlag{Name: "start", Aliases: []string{"s"}, Usage: "Start at <seek> bytes abs. (or rel.) infile offset."},
			&cli.BoolFlag{Name: "upper", Aliases: []string{"u"}, Usage: "Use upper-case hex letters. Default is lower-case."},
			&cli.BoolFlag{Name: "version", Aliases: []string{"v"}, Usage: "Show version string."},
		},
		Action: run,
	}

	err := cmd.Run(context.Background(), splitAttachedShortValueArgs(os.Args))
	if err != nil {
		fmt.Fprintf(os.Stderr, "xxd-go: %v\n", err)

		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	if cmd.Bool("version") {
		_, err := fmt.Fprintf(os.Stdout, "xxd-go %s\n", Version)

		return err
	}

	cols, err := parseIntOption(cmd.String("cols"), -1, "cols")
	if err != nil {
		return err
	}

	groupSize, err := parseIntOption(cmd.String("groupsize"), -1, "groupsize")
	if err != nil {
		return err
	}

	length, err := parseInt64Option(cmd.String("len"), -1, "len")
	if err != nil {
		return err
	}

	opts := xxd.Options{
		Autoskip:  cmd.Bool("autoskip"),
		Bits:      cmd.Bool("bits"),
		Cols:      cols,
		EBCDIC:    cmd.Bool("EBCDIC"),
		GroupSize: groupSize,
		Include:   cmd.Bool("include"),
		Len:       length,
		Plain:     cmd.Bool("plain"),
		Revert:    cmd.Bool("revert"),
		Upper:     cmd.Bool("upper"),
	}

	offsetOpt := cmd.String("offset")
	if offsetOpt != "" {
		displayOffset, err := strconv.ParseInt(offsetOpt, 0, 64)
		if err != nil {
			return fmt.Errorf("invalid offset: %w", err)
		}

		opts.DisplayOffset = displayOffset
	}

	seekOpt := cmd.String("start")
	if seekOpt != "" {
		if strings.HasPrefix(seekOpt, "+") {
			opts.SeekRel = true

			seekOpt = seekOpt[1:]
		} else if strings.HasPrefix(seekOpt, "-") {
			opts.SeekEnd = true

			seekOpt = seekOpt[1:]
		}

		seek, err := strconv.ParseInt(seekOpt, 0, 64)
		if err != nil {
			return fmt.Errorf("invalid seek offset: %w", err)
		}

		opts.Seek = seek
	}

	seekOffsetOpt := cmd.String("seek")
	if seekOffsetOpt != "" {
		offset, err := strconv.ParseInt(seekOffsetOpt, 0, 64)
		if err != nil {
			return fmt.Errorf("invalid seek-offset: %w", err)
		}

		opts.RevertSeek = offset
	}

	args := cmd.Args()

	inName := args.Get(0)
	outName := args.Get(1)

	var input io.ReadCloser = os.Stdin

	if inName != "" && inName != "-" {
		file, err := os.Open(inName)
		if err != nil {
			return err
		}

		defer file.Close()

		input = file
	}

	var output io.WriteCloser = os.Stdout

	if outName != "" && outName != "-" {
		flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

		if opts.Revert {
			flags = os.O_RDWR | os.O_CREATE
		}

		file, err := os.OpenFile(outName, flags, 0666)
		if err != nil {
			return err
		}

		defer file.Close()

		output = file
	}

	opts.VarName = "stdin"

	if inName != "" && inName != "-" {
		opts.VarName = sanitizeVarName(filepath.Base(inName))
	}

	name := cmd.String("name")
	if name != "" {
		opts.VarName = name
	}

	if opts.Revert {
		return xxd.Revert(input, output, opts)
	}

	return xxd.Dump(input, output, opts)
}

func sanitizeVarName(name string) string {
	b := make([]byte, len(name))
	for i := range name {
		ch := name[i]

		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			b[i] = ch
		} else {
			b[i] = '_'
		}
	}

	if len(b) > 0 && b[0] >= '0' && b[0] <= '9' {
		return "_" + string(b)
	}

	return string(b)
}

func splitAttachedShortValueArgs(args []string) []string {
	if len(args) == 0 {
		return nil
	}

	out := make([]string, 0, len(args))

	out = append(out, args[0])

	for _, arg := range args[1:] {
		if len(arg) > 2 && arg[0] == '-' && arg[1] != '-' {
			switch arg[1] {
			case 'c', 'g', 'l', 'n', 'o':
				out = append(out, arg[:2], arg[2:])

				continue
			case 's':
				if strings.HasPrefix(arg, "-seek") {
					out = append(out, arg)

					continue
				}

				out = append(out, arg[:2], arg[2:])

				continue
			}
		}

		out = append(out, arg)
	}

	return out
}

func parseIntOption(raw string, def int, name string) (int, error) {
	if raw == "" {
		return def, nil
	}

	v, err := strconv.ParseInt(raw, 0, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", name, err)
	}

	i := int(v)

	if int64(i) != v {
		return 0, fmt.Errorf("invalid %s: out of range", name)
	}

	return i, nil
}

func parseInt64Option(raw string, def int64, name string) (int64, error) {
	if raw == "" {
		return def, nil
	}

	v, err := strconv.ParseInt(raw, 0, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", name, err)
	}

	return v, nil
}
