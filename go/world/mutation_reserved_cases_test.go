package world

import "testing"

var reservedNameCases = []struct {
	name     string
	reserved bool
}{
	{"CON", true},
	{"con", true},
	{"CoN", true},
	{"CON.txt", true},
	{"con.log", true},
	{"NUL", true},
	{"PRN", true},
	{"AUX", true},
	{"CONIN$", true},
	{"CONOUT$", true},
	{"COM1", true},
	{"COM9", true},
	{"com5", true},
	{"CoM3", true},
	{"LPT1", true},
	{"LPT9", true},
	{"lpt7", true},
	{"LpT9.txt", true},
	{"COM1.txt", true},
	{"lpt1.log", true},
	{"COM10", false},
	{"LPT10", false},
	{"com10", false},
	{"lpt10.txt", false},
	{"COM0", false},
	{"LPT0", false},
	{"COM", false},
	{"LPT", false},
	{"CONSOLE", false},
	{"COM1x", false},
	{"LPT9x", false},
	{"MYCON", false},
}
