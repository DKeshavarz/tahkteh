package viewer

import "errors"

func (b *board) IncreaseHight(input int)error{
	if input < 0 {
		return errors.New("use positive number")
	}

	b.high += input
	return nil
}
func (b *board) DecreaseHight(input int)error{
	if input < 0 {
		return errors.New("use positive number")
	}

	if b.high - input < 1 {
		return errors.New("use smaller number")
	}
	b.high -= input
	return nil
}
func (b *board) IncreaseWidth(input int)error{
	if input < 0 {
		return errors.New("use positive number")
	}
	b.houseSize += input
	return nil
}
func (b *board) DecreaseWidth(input int)error{
	if input < 0 {
		return errors.New("use positive number")
	}
	if b.houseSize - input < 1 {
		return errors.New("use smaller number")
	}
	b.houseSize -= input
	return nil
}