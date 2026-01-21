package helper

import "tahkteh/internal/entity"

func IsEqualSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func IsEqualBoards(a, b [][]*entity.Piece) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}

		for j := range a[i] {
			if *a[i][j] != *b[i][j] {
				return false
			}
		}
	}

	return true
}

func Abs(num int) int{
	if num < 0 {
		return -num
	}
	return num
}
