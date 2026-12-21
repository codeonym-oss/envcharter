// Package fill writes env files: it creates them from specs, generates
// secrets, copies same-as values, and puts a person's answers in place.
package fill

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/codeonym-oss/envcharter/internal/contract"
)

const (
	upper  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower  = "abcdefghijklmnopqrstuvwxyz"
	digits = "0123456789"
	// RFC 3986's unreserved punctuation: safe in env files, URLs and shells.
	safeSymbols = "-._~"
)

func randInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic("no secure randomness: " + err.Error())
	}
	return int(v.Int64())
}

// Secret makes a random value that satisfies d.
func Secret(d *contract.Directive) (string, error) {
	if !d.Generatable() {
		return "", errors.New("nothing here can generate this value: it needs len=, min-len= or policy=, and no type, one-of, same-as, user-supplied or fixed")
	}
	length, classes, atLeast := 40, []string{upper, lower, digits}, 0
	switch d.Policy {
	case "strong-password":
		length, classes, atLeast = 24, append(classes, safeSymbols), 2
	case "hex":
		length, classes = 64, []string{digits + "abcdef"}
	}
	if d.MaxLen != nil {
		length = min(length, *d.MaxLen)
	}
	if d.MinLen != nil {
		length = max(length, *d.MinLen)
	}
	if d.Len != nil {
		length = *d.Len
	}
	if length < 1 {
		return "", errors.New("the length is 0")
	}
	pool, out := "", []byte{}
	for _, c := range classes {
		pool += c
		for range atLeast {
			out = append(out, c[randInt(len(c))])
		}
	}
	for len(out) < length {
		out = append(out, pool[randInt(len(pool))])
	}
	for i := len(out) - 1; i > 0; i-- { // positions must not reveal the classes
		j := randInt(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	if bad := d.CheckValue(string(out)); len(bad) > 0 {
		return "", fmt.Errorf("generated a value its own directive rejects: %s", bad[0].Detail)
	}
	return string(out), nil
}
