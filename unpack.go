package main

import (
	"errors"
	"strconv"
	"unicode"
)

// Unpack Unpacks symbols by digits next to them
func Unpack(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	err := validate(str)
	if err != nil {
		return "", err
	}

	res := ""
	prev := ""
	mul := 1
	prevIsMul := false

	for _, it := range str {
		if prev == "" {
			prev = string(it)
		}
		isMul := isMultiplicator(it) && !isEscape([]rune(prev)[0])
		isEsc := isEscape(it)

		if isMul {
			if !prevIsMul && it == '0' {
				return "", errors.New("zero digit")
			}
			newMul, _ := strconv.Atoi(string(it))
			if !prevIsMul {
				mul = newMul
			} else {
				mul = mul*10 + newMul
			}
		}

		for i := 1; i < mul; i++ {
			if isMul && !isEsc {
				res += prev
			}
		}
		if !isMul && !isEsc {
			res += string(it)
		}

		if !isMul {
			mul = 1
			prevIsMul = false
		} else {
			prevIsMul = true
		}
		if !prevIsMul {
			prev = string(it)
		}
	}
	return res, nil
}

func validate(str string) error {
	if str == "" {
		return errors.New("empty input")
	}
	if []rune(str)[0] == '\\' {
		return errors.New("starts with \\")
	}
	if unicode.IsDigit([]rune(str)[0]) {
		return errors.New("starts with digit")
	}
	if []rune(str)[len(str)-1] == '\\' {
		return errors.New("ends with \\")
	}
	return nil
}

func isEscape(r rune) bool {
	if r == '\\' {
		return true
	}
	return false
}

func isMultiplicator(r rune) bool {
	if (r >= '0') && (r <= '9') {
		return true
	}
	return false
}
