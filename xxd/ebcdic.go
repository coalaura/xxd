package xxd

// IBM EBCDIC 1047 to ASCII
var EbcdicToASCII = buildEBCDIC1047Display()

func buildEBCDIC1047Display() [256]byte {
	var t [256]byte

	for i := range t {
		t[i] = '.'
	}

	t[0x40] = ' '

	// common ASCII punctuation in 1047
	t[0x4B] = '.'
	t[0x4C] = '<'
	t[0x4D] = '('
	t[0x4E] = '+'
	t[0x4F] = '|'
	t[0x50] = '&'
	t[0x5A] = '!'
	t[0x5B] = '$'
	t[0x5C] = '*'
	t[0x5D] = ')'
	t[0x5E] = ';'
	t[0x5F] = '^'
	t[0x60] = '-'
	t[0x61] = '/'
	t[0x6B] = ','
	t[0x6C] = '%'
	t[0x6D] = '_'
	t[0x6E] = '>'
	t[0x6F] = '?'
	t[0x79] = '`'
	t[0x7A] = ':'
	t[0x7B] = '#'
	t[0x7C] = '@'
	t[0x7D] = '\''
	t[0x7E] = '='
	t[0x7F] = '"'
	t[0xA1] = '~'
	t[0xAD] = '['
	t[0xBD] = ']'
	t[0xC0] = '{'
	t[0xD0] = '}'
	t[0xE0] = '\\'

	// a-i, j-r, s-z
	for i := range 9 {
		t[0x81+byte(i)] = byte('a' + i)
		t[0x91+byte(i)] = byte('j' + i)
	}
	for i := range 8 {
		t[0xA2+byte(i)] = byte('s' + i)
	}

	// A-I, J-R, S-Z
	for i := range 9 {
		t[0xC1+byte(i)] = byte('A' + i)
		t[0xD1+byte(i)] = byte('J' + i)
	}

	for i := range 8 {
		t[0xE2+byte(i)] = byte('S' + i)
	}

	// 0-9
	for i := range 10 {
		t[0xF0+byte(i)] = byte('0' + i)
	}

	return t
}
