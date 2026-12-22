package attendance

import "errors"

var ErrAlreadyClockedIn = errors.New("Employee has alreayd clocked in today")
var ErrAlreadyClockedOut = errors.New("employee has already clocked out or has not clocked in")