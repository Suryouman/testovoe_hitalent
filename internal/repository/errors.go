package repository

import "errors"

var ErrDuplicateName = errors.New("department with this name already exists in this parent")
