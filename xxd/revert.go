package xxd

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
)

//lint:ignore ST1005 intentional title case and punctuation
var ErrCannotSeekBackwards = errors.New("Sorry, cannot seek backwards.")

func Revert(in io.Reader, out io.Writer, opts Options) error {
	if opts.Plain {
		return revertPlain(in, out)
	}

	br := bufio.NewReader(in)

	seeker, isSeeker := out.(io.WriteSeeker)

	var outPos int64

	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimRight(line, "\r\n")

			before, after, ok := bytes.Cut(line, []byte{':'})
			if ok {
				offsetStr := string(bytes.TrimSpace(before))

				offset, perr := strconv.ParseInt(offsetStr, 16, 64)
				if perr == nil {
					targetOffset := offset + opts.RevertSeek

					if isSeeker {
						_, serr := seeker.Seek(targetOffset, io.SeekStart)
						if serr != nil {
							return serr
						}

						outPos = targetOffset
					} else {
						if targetOffset < outPos {
							return ErrCannotSeekBackwards
						}

						if targetOffset > outPos {
							zerr := writeZeroes(out, targetOffset-outPos)
							if zerr != nil {
								return zerr
							}

							outPos = targetOffset
						}
					}

					hexPart := after

					doubleSpace := bytes.Index(hexPart, []byte("  "))
					if doubleSpace != -1 {
						hexPart = hexPart[:doubleSpace]
					}

					n, werr := writeHexChars(out, hexPart)
					if werr != nil {
						return werr
					}

					outPos += int64(n)
				}
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func writeHexChars(w io.Writer, data []byte) (int, error) {
	var (
		value   byte
		hasHalf bool
	)

	buf := make([]byte, 0, len(data)/2+1)

	for _, b := range data {
		nibble, ok := hexNibble(b)
		if !ok {
			continue
		}

		if !hasHalf {
			value = nibble << 4
			hasHalf = true
		} else {
			value |= nibble
			buf = append(buf, value)
			hasHalf = false
		}
	}

	if len(buf) == 0 {
		return 0, nil
	}

	n, err := w.Write(buf)
	if err != nil {
		return n, err
	}

	if n != len(buf) {
		return n, io.ErrShortWrite
	}

	return n, nil
}

func revertPlain(in io.Reader, out io.Writer) error {
	inBuf := make([]byte, 32*1024)
	outBuf := make([]byte, 0, 16*1024)

	var (
		value   byte
		hasHalf bool
	)

	flush := func() error {
		if len(outBuf) == 0 {
			return nil
		}

		n, err := out.Write(outBuf)
		if err != nil {
			return err
		}

		if n != len(outBuf) {
			return io.ErrShortWrite
		}

		outBuf = outBuf[:0]

		return nil
	}

	for {
		n, err := in.Read(inBuf)
		if n > 0 {
			for _, b := range inBuf[:n] {
				nibble, ok := hexNibble(b)
				if !ok {
					continue
				}

				if !hasHalf {
					value = nibble << 4
					hasHalf = true

					continue
				}

				value |= nibble

				outBuf = append(outBuf, value)
				hasHalf = false

				if len(outBuf) == cap(outBuf) {
					ferr := flush()
					if ferr != nil {
						return ferr
					}
				}
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}
	}

	return flush()
}

func hexNibble(b byte) (byte, bool) {
	if b >= '0' && b <= '9' {
		return b - '0', true
	}

	if b >= 'a' && b <= 'f' {
		return b - 'a' + 10, true
	}

	if b >= 'A' && b <= 'F' {
		return b - 'A' + 10, true
	}

	return 0, false
}

func writeZeroes(w io.Writer, n int64) error {
	var zeros [4096]byte

	for n > 0 {
		chunk := len(zeros)
		if int64(chunk) > n {
			chunk = int(n)
		}

		written, err := w.Write(zeros[:chunk])
		if err != nil {
			return err
		}
		if written != chunk {
			return io.ErrShortWrite
		}

		n -= int64(written)
	}

	return nil
}
