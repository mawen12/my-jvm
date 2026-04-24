package vmutils

func DecodeMUTF8(bytes []byte) string {
	uftlen := len(bytes)
	chars := make([]uint16, uftlen)

	var c, char2, char3 uint16
	count := 0
	chars_count := 0

	for count < uftlen {
		c = uint16(bytes[count])
		if c > 127 {
			break
		}
		count++
		chars[chars_count] = c
		chars_count++
	}

	for count < uftlen {
		c = uint16(bytes[count])
		switch c >> 4 {
		case 0, 1, 2, 3, 4, 5, 6, 7:
			count++
			chars[chars_count] = c
			chars_count++
		case 12, 13:
			count += 2
			if count > uftlen {
				panic("malformed input: partial character at end")
			}
			char2 = uint16(bytes[count-1])
			if char2&0xC0 != 0x80 {
				
			}
		}
	}
}
