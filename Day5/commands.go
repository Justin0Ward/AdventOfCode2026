package main

import "strconv"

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

func cmd_octal(dis string, n []int) string {
	return "octal"
}

func cmd_backspace(dis string, n []int) string {
	if len(dis) > 1 {
		dis = dis[:len(dis)-1]
	} else if len(dis) == 1 {
		return "0"
	}
	return dis
}
