package xxd

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

const (
	HexLower = "0123456789abcdef"
	HexUpper = "0123456789ABCDEF"
)

func Dump(in io.Reader, out io.Writer, opts Options) error {
	opts.resolveDefaults()

	offset, err := applySeek(in, opts)
	if err != nil {
		return err
	}
	opts.Seek = offset

	bw := bufio.NewWriter(out)

	var dumpErr error

	if opts.Include {
		dumpErr = dumpInclude(in, bw, opts)
	} else if opts.Plain {
		dumpErr = dumpPlain(in, bw, opts)
	} else {
		dumpErr = dumpStandard(in, bw, opts)
	}

	if flushErr := bw.Flush(); dumpErr == nil {
		dumpErr = flushErr
	}

	return dumpErr
}

func dumpStandard(in io.Reader, bw *bufio.Writer, opts Options) error {
	buf := make([]byte, opts.Cols)

	// 8(offset) + 2(: ) + cols*8(bits) + cols(spaces) + 2(  ) + cols(ascii) + 1(\n)
	lineBuf := make([]byte, 0, 10+opts.Cols*10+opts.Cols+3)

	hexAlpha := HexLower
	if opts.Upper {
		hexAlpha = HexUpper
	}

	var (
		offset    = opts.Seek
		totalRead int64
		zeros     []byte
		zeroRun   int
	)

	if opts.Autoskip {
		zeros = make([]byte, opts.Cols)
	}

	flushZeroRun := func() error {
		if !opts.Autoskip || zeroRun == 0 {
			return nil
		}

		switch zeroRun {
		case 1:
			// first zero line was already emitted
		case 2:
			var err error

			lineBuf, err = writeStandardLine(bw, lineBuf, zeros, offset-int64(opts.Cols), opts, hexAlpha)
			if err != nil {
				return err
			}
		default:
			_, err := bw.WriteString("*\n")
			if err != nil {
				return err
			}
		}

		zeroRun = 0

		return nil
	}

	for {
		readLen := int64(opts.Cols)
		if opts.Len != -1 && opts.Len-totalRead < readLen {
			readLen = opts.Len - totalRead
		}

		if readLen <= 0 {
			break
		}

		n, rerr := io.ReadFull(in, buf[:readLen])
		if n == 0 {
			if rerr == io.EOF {
				break
			}

			return rerr
		}

		chunk := buf[:n]

		if opts.Autoskip && n == opts.Cols && bytes.Equal(chunk, zeros) {
			if zeroRun == 0 {
				var err error

				lineBuf, err = writeStandardLine(bw, lineBuf, chunk, offset, opts, hexAlpha)
				if err != nil {
					return err
				}
			}

			zeroRun++
		} else {
			err := flushZeroRun()
			if err != nil {
				return err
			}

			lineBuf, err = writeStandardLine(bw, lineBuf, chunk, offset, opts, hexAlpha)
			if err != nil {
				return err
			}
		}

		offset += int64(n)
		totalRead += int64(n)

		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF || (opts.Len != -1 && totalRead >= opts.Len) {
			break
		}
		if rerr != nil {
			return rerr
		}
	}

	err := flushZeroRun()
	if err != nil {
		return err
	}

	return nil
}

func writeStandardLine(bw *bufio.Writer, lineBuf []byte, chunk []byte, offset int64, opts Options, hexAlpha string) ([]byte, error) {
	n := len(chunk)

	lineBuf = lineBuf[:0]

	lineBuf = appendHex(lineBuf, uint64(offset+opts.DisplayOffset), 8, hexAlpha)
	lineBuf = append(lineBuf, ':', ' ')

	for i := range opts.Cols {
		if i < n {
			b := chunk[i]

			if opts.Bits {
				lineBuf = appendBits(lineBuf, b)
			} else {
				lineBuf = append(lineBuf, hexAlpha[b>>4], hexAlpha[b&0x0F])
			}
		} else {
			pad := 2
			if opts.Bits {
				pad = 8
			}

			for range pad {
				lineBuf = append(lineBuf, ' ')
			}
		}

		if opts.GroupSize > 0 && (i+1)%opts.GroupSize == 0 && i != opts.Cols-1 {
			lineBuf = append(lineBuf, ' ')
		}
	}

	lineBuf = append(lineBuf, ' ', ' ')

	for i := range n {
		b := chunk[i]

		if opts.EBCDIC {
			b = EbcdicToASCII[b]
		}

		if b >= 32 && b <= 126 {
			lineBuf = append(lineBuf, b)
		} else {
			lineBuf = append(lineBuf, '.')
		}
	}

	lineBuf = append(lineBuf, '\n')

	_, err := bw.Write(lineBuf)
	if err != nil {
		return lineBuf, err
	}

	return lineBuf, nil
}

func dumpPlain(in io.Reader, bw *bufio.Writer, opts Options) error {
	readSize := opts.Cols
	if readSize <= 0 {
		readSize = 32 * 1024
	}

	buf := make([]byte, readSize)

	hexAlpha := HexLower
	if opts.Upper {
		hexAlpha = HexUpper
	}

	var (
		total    int64
		onLine   int
		wroteAny bool
	)

	for {
		readLen := len(buf)
		if opts.Len != -1 {
			remaining := opts.Len - total
			if remaining <= 0 {
				break
			}

			if int64(readLen) > remaining {
				readLen = int(remaining)
			}
		}

		n, err := in.Read(buf[:readLen])
		if n > 0 {
			for _, b := range buf[:n] {
				werr := bw.WriteByte(hexAlpha[b>>4])
				if werr != nil {
					return werr
				}

				werr = bw.WriteByte(hexAlpha[b&0x0F])
				if werr != nil {
					return werr
				}

				wroteAny = true

				if opts.Cols > 0 {
					onLine++
					if onLine == opts.Cols {
						werr = bw.WriteByte('\n')
						if werr != nil {
							return werr
						}

						onLine = 0
					}
				}
			}

			total += int64(n)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}
	}

	if wroteAny && (opts.Cols == 0 || onLine != 0) {
		if err := bw.WriteByte('\n'); err != nil {
			return err
		}
	}

	return nil
}

func dumpInclude(in io.Reader, bw *bufio.Writer, opts Options) error {
	hexAlpha := HexLower
	prefix := "0x"

	if opts.Upper {
		hexAlpha = HexUpper
		prefix = "0X"
	}

	emitDecl := opts.VarName != "" && opts.VarName != "stdin"

	if emitDecl {
		_, err := fmt.Fprintf(bw, "unsigned char %s[] = {\n", opts.VarName)
		if err != nil {
			return err
		}
	}

	buf := make([]byte, opts.Cols)

	var (
		total    int64
		wroteAny bool
	)

	for {
		readLen := opts.Cols
		if opts.Len != -1 && opts.Len-total < int64(readLen) {
			readLen = int(opts.Len - total)
		}

		if readLen <= 0 {
			break
		}

		n, err := io.ReadFull(in, buf[:readLen])
		if n == 0 {
			if err == io.EOF {
				break
			}

			return err
		}

		if wroteAny {
			_, werr := bw.WriteString(",\n")
			if werr != nil {
				return werr
			}
		}
		wroteAny = true

		_, werr := bw.WriteString("  ")
		if werr != nil {
			return werr
		}

		for i := range n {
			if i > 0 {
				_, werr = bw.WriteString(", ")
				if werr != nil {
					return werr
				}
			}

			b := buf[i]

			_, werr = bw.WriteString(prefix)
			if werr != nil {
				return werr
			}

			werr = bw.WriteByte(hexAlpha[b>>4])
			if werr != nil {
				return werr
			}

			werr = bw.WriteByte(hexAlpha[b&0x0F])
			if werr != nil {
				return werr
			}
		}

		total += int64(n)

		if err == io.EOF || err == io.ErrUnexpectedEOF || (opts.Len != -1 && total >= opts.Len) {
			break
		}

		if err != nil {
			return err
		}
	}

	if wroteAny {
		if err := bw.WriteByte('\n'); err != nil {
			return err
		}
	}

	if emitDecl {
		_, err := fmt.Fprintf(bw, "};\nunsigned int %s_len = %d;\n", opts.VarName, total)
		if err != nil {
			return err
		}
	}

	return nil
}

func applySeek(in io.Reader, opts Options) (int64, error) {
	if opts.Seek == 0 && !opts.SeekRel && !opts.SeekEnd {
		return 0, nil
	}

	if seeker, ok := in.(io.Seeker); ok {
		whence := io.SeekStart

		if opts.SeekRel {
			whence = io.SeekCurrent
		}

		if opts.SeekEnd {
			whence = io.SeekEnd

			opts.Seek = -opts.Seek
		}

		absOffset, err := seeker.Seek(opts.Seek, whence)
		if err == nil {
			return absOffset, nil
		}

		if opts.SeekEnd {
			return 0, err
		}
	} else if opts.SeekEnd {
		return 0, fmt.Errorf("end seek not supported on unseekable streams")
	}

	if opts.Seek < 0 {
		return 0, fmt.Errorf("negative seek not supported on unseekable streams")
	}

	_, err := io.CopyN(io.Discard, in, opts.Seek)
	return opts.Seek, err
}

func appendHex(dst []byte, val uint64, width int, alpha string) []byte {
	_ = alpha[15]

	for i := width - 1; i >= 0; i-- {
		shift := i * 4

		dst = append(dst, alpha[(val>>shift)&0xF])
	}

	return dst
}

func appendBits(dst []byte, b byte) []byte {
	for i := 7; i >= 0; i-- {
		if (b & (1 << i)) != 0 {
			dst = append(dst, '1')
		} else {
			dst = append(dst, '0')
		}
	}

	return dst
}
