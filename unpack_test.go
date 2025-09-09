package main

import (
	"testing"
)

func TestUnpack(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		err      bool
	}{
		{"a4bc2d5e", "aaaabccddddde", false},
		{"a10bc2d5e", "aaaaaaaaaabccddddde", false},
		{"abcd", "abcd", false},
		{"45", "", true}, // некорректная строка (цифра без символа)
		{"", "", false},
		{"qwe\\4\\5", "qwe45", false},
		{"qwe\\45", "qwe44444", false},
		{"a0b", "", true},
		{"\\3abc", "", true},
		{"a\\3b", "a3b", false},
		{"\\", "", true}, // строка завершается на escape
		{"\\a3", "", true},
		{"a\\3", "a3", false},
		{"a\\", "", true},
	}

	for _, test := range tests {
		result, err := Unpack(test.input)
		if test.err {
			if err == nil {
				t.Errorf("Ожидалась ошибка для входа '%s', но получен результат '%s'", test.input, result)
			}
		} else {
			if err != nil {
				t.Errorf("Ошибка для входа '%s': %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("Для входа '%s' ожидался '%s', получено '%s'", test.input, test.expected, result)
			}
		}
	}
}
