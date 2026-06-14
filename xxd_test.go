package main

import (
	"bytes"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"xxd/xxd"
)

type test struct {
	name  string
	input string
	opts  xxd.Options
}

func runRealXXD(t *testing.T, input string, opts xxd.Options, revert bool) string {
	t.Helper()

	if _, err := exec.LookPath("xxd"); err != nil {
		t.Skip("xxd not found in PATH, skipping integration test")
	}

	var args []string

	if opts.Autoskip {
		args = append(args, "-a")
	}

	if opts.Bits {
		args = append(args, "-b")
	}

	if opts.EBCDIC {
		args = append(args, "-E")
	}

	if opts.Include {
		args = append(args, "-i")
	}

	if opts.Plain {
		args = append(args, "-p")
	}

	if opts.Upper {
		args = append(args, "-u")
	}

	if revert {
		args = append(args, "-r")
	}

	if opts.Cols > 0 {
		args = append(args, "-c", strconv.Itoa(opts.Cols))
	}

	if opts.GroupSize != -1 && !revert {
		args = append(args, "-g", strconv.Itoa(opts.GroupSize))
	}

	if opts.Len >= 0 {
		args = append(args, "-l", strconv.FormatInt(opts.Len, 10))
	}

	if opts.Seek != 0 || opts.SeekRel || opts.SeekEnd {
		seek := strconv.FormatInt(opts.Seek, 10)

		if opts.SeekRel {
			seek = "+" + seek
		} else if opts.SeekEnd {
			seek = "-" + seek
		}

		args = append(args, "-s", seek)
	}

	if opts.RevertSeek != 0 {
		args = append(args, "-seek", strconv.FormatInt(opts.RevertSeek, 10))
	}

	cmd := exec.Command("xxd", args...)

	cmd.Stdin = strings.NewReader(input)

	out, err := cmd.Output()
	if err != nil {
		var stderr string

		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}

		t.Fatalf("Failed to run real xxd: %v\nStderr: %s", err, stderr)
	}

	outStr := strings.ReplaceAll(string(out), "standard_input", "stdin")

	return outStr
}

func TestDumpIntegration(t *testing.T) {
	tests := []test{
		{
			name:  "Standard Dump",
			input: "Hello World!\n",
			opts:  xxd.Options{Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Standard Empty",
			input: "",
			opts:  xxd.Options{Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Plain Dump",
			input: "Hello World!\n",
			opts:  xxd.Options{Plain: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Plain Empty",
			input: "",
			opts:  xxd.Options{Plain: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Include Dump",
			input: "Hello",
			opts:  xxd.Options{Include: true, VarName: "stdin", Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Include Empty",
			input: "",
			opts:  xxd.Options{Include: true, VarName: "stdin", Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Bits Dump",
			input: "Hi",
			opts:  xxd.Options{Bits: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Bits Group Zero",
			input: "abcdef",
			opts:  xxd.Options{Bits: true, Cols: 6, GroupSize: 0, Len: -1},
		},
		{
			name:  "Length and Seek",
			input: "0123456789",
			opts:  xxd.Options{Len: 4, Seek: 2, Cols: -1, GroupSize: -1},
		},
		{
			name:  "Length Zero",
			input: "0123456789",
			opts:  xxd.Options{Len: 0, Cols: -1, GroupSize: -1},
		},
		{
			name:  "Relative Seek",
			input: "0123456789abcdef",
			opts:  xxd.Options{Seek: 3, SeekRel: true, Len: 5, Cols: -1, GroupSize: -1},
		},
		{
			name:  "Custom Cols and GroupSize",
			input: "0123456789",
			opts:  xxd.Options{Cols: 8, GroupSize: 4, Len: -1},
		},
		{
			name:  "Custom Cols Group Zero",
			input: "0123456789abcdef",
			opts:  xxd.Options{Cols: 8, GroupSize: 0, Len: -1},
		},
		{
			name:  "Plain Custom Cols",
			input: "abcdefghijklmnopqrstuvwxyz",
			opts:  xxd.Options{Plain: true, Cols: 7, GroupSize: -1, Len: -1},
		},
		{
			name:  "Include Custom Cols",
			input: "abcdefghijklmnopqrstuvwxyz",
			opts:  xxd.Options{Include: true, VarName: "stdin", Cols: 7, GroupSize: -1, Len: -1},
		},
		{
			name:  "Upper Standard",
			input: "\xab\xcd\xefHello",
			opts:  xxd.Options{Upper: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Upper Plain",
			input: "\xab\xcd\xefHello",
			opts:  xxd.Options{Upper: true, Plain: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Upper Include",
			input: "\xab\xcd\xefHello",
			opts:  xxd.Options{Upper: true, Include: true, VarName: "stdin", Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "EBCDIC Right Column",
			input: "ABCxyz09!@\n",
			opts:  xxd.Options{EBCDIC: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Autoskip",
			input: strings.Repeat("A", 16) + strings.Repeat("\x00", 32) + strings.Repeat("B", 16),
			opts:  xxd.Options{Autoskip: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Autoskip Two Zero Lines",
			input: strings.Repeat("\x00", 32),
			opts:  xxd.Options{Autoskip: true, Cols: -1, GroupSize: -1, Len: -1},
		},
		{
			name:  "Autoskip Three Zero Lines",
			input: strings.Repeat("A", 16) + strings.Repeat("\x00", 48) + strings.Repeat("B", 16),
			opts:  xxd.Options{Autoskip: true, Cols: -1, GroupSize: -1, Len: -1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := runRealXXD(t, tt.input, tt.opts, false)

			var out bytes.Buffer

			err := xxd.Dump(strings.NewReader(tt.input), &out, tt.opts)
			if err != nil {
				t.Fatalf("Dump failed: %v", err)
			}

			if got := out.String(); got != expected {
				t.Errorf("Output mismatch.\nGot:\n%s\nExpected:\n%s", got, expected)
			}
		})
	}
}

func TestRevertIntegration(t *testing.T) {
	tests := []test{
		{
			name: "Revert Standard",
			input: `00000000: 4865 6c6c 6f20 576f 726c 6421 0a                 Hello World!.
`,
			opts: xxd.Options{},
		},
		{
			name: "Revert Plain",
			input: `48656c6c6f20576f726c64210a
`,
			opts: xxd.Options{Plain: true},
		},
		{
			name: "Revert Ignores Garbage",
			input: `zzzz zzzz zzzz
00000000: 4865 6c6c 6f20 576f 726c 6421 0a                 Hello World!.
zzzz zzzz
`,
			opts: xxd.Options{},
		},
		{
			name: "Revert Standard Uppercase",
			input: `00000000: 4865 6C6C 6F20 576F 726C 6421 0A                 Hello World!.
`,
			opts: xxd.Options{},
		},
		{
			name:  "Revert Plain Mixed Whitespace",
			input: "48 65\t6c\n6c 6f 20 57 6f 72 6c 64 21 0a\n",
			opts:  xxd.Options{Plain: true},
		},
		{
			name:  "Revert Plain Odd Trailing Nibble",
			input: "48656c6c6f20576f726c64210\n",
			opts:  xxd.Options{Plain: true},
		},
		{
			name: "Revert Standard Forward Gap",
			input: `00000000: 41
00000010: 42
`,
			opts: xxd.Options{},
		},
		{
			name: "Revert Standard Seek Offset",
			input: `00000000: 4142
`,
			opts: xxd.Options{RevertSeek: 4},
		},
		{
			name: "Revert Standard Stops At ASCII Column",
			input: `00000000: 4142 4344  3132333441424344
`,
			opts: xxd.Options{},
		},
		{
			name:  "Revert Plain Very Long Single Line",
			input: strings.Repeat("41", 70*1024) + "\n",
			opts:  xxd.Options{Plain: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := runRealXXD(t, tt.input, tt.opts, true)

			var out bytes.Buffer

			err := xxd.Revert(strings.NewReader(tt.input), &out, tt.opts)
			if err != nil {
				t.Fatalf("Revert failed: %v", err)
			}

			if got := out.String(); got != expected {
				t.Errorf("Revert mismatch.\nGot: %q\nExpected: %q", got, expected)
			}
		})
	}
}
