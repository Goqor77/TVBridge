package main

import "fmt"

// Track only buttons injected by TVBridge; never release unrelated local input.
type mouseState uint8

func (s *mouseState) click(button int, down bool) (uintptr, error) {
	if button < 1 || button > 3 {
		return 0, fmt.Errorf("invalid mouse button")
	}
	bit := mouseState(1 << (button - 1))
	if down == (*s&bit != 0) {
		return 0, nil
	}
	flag := uintptr(2 << (2 * (button - 1)))
	if down {
		*s |= bit
	} else {
		*s &^= bit
		flag <<= 1
	}
	return flag, nil
}
func (s *mouseState) release() uintptr {
	var flags uintptr
	for i := 1; i <= 3; i++ {
		f, _ := s.click(i, false)
		flags |= f
	}
	return flags
}
