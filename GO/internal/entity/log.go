package entity

import "time"

type Log struct {
	timeStart time.Time
	path      string
	timeEnd   time.Time
}
