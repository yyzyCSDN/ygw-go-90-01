package model

import "errors"

var (
	ErrServoEnableFailed = errors.New("servo enable failed")
	ErrUnknownZone       = errors.New("unknown safety zone")
	ErrToolLockTimeout   = errors.New("tool lock confirm timeout")
	ErrEStopActive       = errors.New("emergency stop active")
	ErrFenceOpen         = errors.New("fence door open")
	ErrStateWriteback    = errors.New("state writeback failed")
	ErrSnapshotArchive   = errors.New("snapshot archive failed")
)
