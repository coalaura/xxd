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
		Usage: "make a hexdump or do the reverse.",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "autoskip", Aliases: []string{"a"}, Usage: "toggle autoskip: A single '*' replaces nul-lines. Default off."},
			&cli.BoolFlag{Name: "bits", Aliases: []string{"b"}, Usage: "Switch to bits (binary digits) dump, rather than hexdump."},
			&cli.IntFlag{Name: "cols", Aliases: []string{"c"}, Value: -1, Usage: "format <cols> octets per line."},
			&cli.BoolFlag{Name: "EBCDIC", Aliases: []string{"E"}, Usage: "Change the character encoding in the righthand column from ASCII to EBCDIC."},
			&cli.IntFlag{Name: "groupsize", Aliases: []string{"g"}, Value: -1, Usage: "separate the output of every <bytes> bytes by a whitespace."},
			&cli.BoolFlag{Name: "include", Aliases: []string{"i"}, Usage: "output in C include file style."},
			&cli.Int64Flag{Name: "len", Aliases: []string{"l"}, Value: -1, Usage: "stop after writing <len> octets."},
			&cli.BoolFlag{Name: "plain", Aliases: []string{"p", "ps", "postscript"}, Usage: "output in postscript continuous hexdump style."},
			&cli.BoolFlag{Name: "revert", Aliases: []string{"r"}, Usage: "reverse operation: convert (or patch) hexdump into binary."},
			&cli.StringFlag{Name: "seek-offset", Usage: "When used after -r: revert with <offset> added to file positions."},
			&cli.StringFlag{Name: "seek", Aliases: []string{"s"}, Usage: "start at <seek> bytes abs. (or rel.) infile offset."},
			&cli.BoolFlag{Name: "upper", Aliases: []string{"u"}, Usage: "use upper case hex letters. Default is lower case."},
		},
		Action: run,
	}

	err := cmd.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "xxd: %v\n", err)

		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	opts := xxd.Options{
		Autoskip:  cmd.Bool("autoskip"),
		Bits:      cmd.Bool("bits"),
		Cols:      int(cmd.Int("cols")),
		EBCDIC:    cmd.Bool("EBCDIC"),
		GroupSize: int(cmd.Int("groupsize")),
		Include:   cmd.Bool("include"),
		Len:       cmd.Int64("len"),
		Plain:     cmd.Bool("plain"),
		Revert:    cmd.Bool("revert"),
		Upper:     cmd.Bool("upper"),
	}

	seekOpt := cmd.String("seek")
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

	seekOffsetOpt := cmd.String("seek-offset")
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

	if outName != "" {
		flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

		if opts.Revert && !opts.Plain {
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
