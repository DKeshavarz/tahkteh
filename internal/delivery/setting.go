package delivery

import (
	"strconv"
	"tahkteh/pkg/shell"
)

const (
	hightDelta = 2
	wightDelta = 2
)

// inch {op:num}
func (h *handler) increaseHight(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) > 1 {
		return ErrInvalidArgs
	}

	num := hightDelta
	if len(args) == 1 {
		var err error
		num, err = strconv.Atoi(args[0])
		if err != nil {
			return err
		}
	}

	if err := h.viewer.IncreaseHight(num); err != nil {
		return err
	}
	return nil
}

// sech {op:num}
func (h *handler) decreaseHight(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) > 1 {
		return ErrInvalidArgs
	}

	num := hightDelta
	if len(args) == 1 {
		var err error
		num, err = strconv.Atoi(args[0])
		if err != nil {
			return err
		}
	}

	if err := h.viewer.DecreaseHight(num); err != nil {
		return err
	}
	return nil
}

// inch {op:num}
func (h *handler) increaseWidth(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) > 1 {
		return ErrInvalidArgs
	}

	num := wightDelta
	if len(args) == 1 {
		var err error
		num, err = strconv.Atoi(args[0])
		if err != nil {
			return err
		}
	}

	if err := h.viewer.IncreaseWidth(num); err != nil {
		return err
	}
	return nil
}

// sech {op:num}
func (h *handler) decreaseWidth(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) > 1 {
		return ErrInvalidArgs
	}

	num := wightDelta
	if len(args) == 1 {
		var err error
		num, err = strconv.Atoi(args[0])
		if err != nil {
			return err
		}
	}

	if err := h.viewer.DecreaseWidth(num); err != nil {
		return err
	}
	return nil
}
