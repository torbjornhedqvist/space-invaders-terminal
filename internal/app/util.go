package app

import "strconv"

func num(n int) string { return strconv.Itoa(n) }

func dims(c, r int) string { return strconv.Itoa(c) + "x" + strconv.Itoa(r) }
