package main

import (
	"strconv"
)

func cmd_append(dis string, n []int) string {
	disValue, _ := strconv.Atoi(dis)
	if disValue == 0 {
		return strconv.Itoa(n[0])
	} else {
		return dis + strconv.Itoa(n[0])
	}
}

func cmd_multiply(dis string, n []int) string {
	disValue, _ := strconv.Atoi(dis)
	if disValue == 0 {
		return dis
	} else {
		disValue *= n[0]
		return strconv.Itoa(disValue)
	}
}

func cmd_divide(dis string, n []int) string {
	disValue, _ := strconv.Atoi(dis)
	disValue /= n[0]
	return strconv.Itoa(disValue)
}

func cmd_replace(dis string, n []int) string {
	temp := []byte(dis)
	for i := range temp {
		if temp[i] == byte(n[0]+'0') {
			temp[i] = byte(n[1] + '0')
		}
	}
	return string(temp)
}

func cmd_octal(dis string, _ []int) string {
	disValue, _ := strconv.Atoi(dis)
	if disValue == 0 {
		return "0"
	}

	// n can't be negative with this but shifting (so we just throw away the negative if it is)
	dV := uint(disValue)

	// 22 because that is that maximum 3bit octal in an int64
	var buf [22]byte

	i := len(buf)
	for dV > 0 {
		i--
		// mask just the last three bits with 0b0111 or 7
		b := dV & 0b111
		buf[i] = byte(b) + '0'
		// bitshift by 3 (for next three bits, also equivilant to dividtion by 8)
		dV >>= 3
	}

	return string(buf[i:])

	// all that above, or just do this:
	// disValue, _ := strconv.Atoi(dis)
	// return strconv.FormatInt(int64(disValue), 8)
}

func cmd_backspace(dis string, _ []int) string {
	if len(dis) > 1 {
		dis = dis[:len(dis)-1]
	} else if len(dis) == 1 {
		return "0"
	}
	return dis
}
