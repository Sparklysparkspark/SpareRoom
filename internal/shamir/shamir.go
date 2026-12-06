// Package shamir splits a secret into pieces so that any `threshold` of them
// rebuild it and fewer reveal nothing. It is Shamir's Secret Sharing over
// GF(2^8), applied byte by byte.
package shamir

import (
	"crypto/rand"
	"errors"
)

// Share is one piece. X is its position (1..255) and must travel with Y.
type Share struct {
	X byte
	Y []byte
}

// Split returns n shares of secret, any threshold of which rebuild it.
func Split(secret []byte, n, threshold int) ([]Share, error) {
	switch {
	case len(secret) == 0:
		return nil, errors.New("shamir: empty secret")
	case threshold < 2:
		return nil, errors.New("shamir: threshold must be at least 2")
	case n < threshold:
		return nil, errors.New("shamir: fewer shares than threshold")
	case n > 255:
		return nil, errors.New("shamir: at most 255 shares")
	}

	shares := make([]Share, n)
	for i := range shares {
		shares[i] = Share{X: byte(i + 1), Y: make([]byte, len(secret))}
	}

	coeffs := make([]byte, threshold) // coeffs[0] is the secret byte
	for b, s := range secret {
		coeffs[0] = s
		if _, err := rand.Read(coeffs[1:]); err != nil {
			return nil, err
		}
		for i := range shares {
			shares[i].Y[b] = eval(coeffs, shares[i].X)
		}
	}
	return shares, nil
}

// Combine rebuilds the secret from at least threshold distinct shares. With
// too few shares it returns garbage rather than an error, because a share
// alone can't tell how many were needed.
func Combine(shares []Share) ([]byte, error) {
	if len(shares) < 2 {
		return nil, errors.New("shamir: need at least 2 shares")
	}
	size := len(shares[0].Y)
	seen := map[byte]bool{}
	for _, s := range shares {
		if s.X == 0 || seen[s.X] {
			return nil, errors.New("shamir: duplicate or invalid share")
		}
		if len(s.Y) != size {
			return nil, errors.New("shamir: shares have different lengths")
		}
		seen[s.X] = true
	}

	secret := make([]byte, size)
	for b := range secret {
		// Lagrange interpolation at x = 0.
		var acc byte
		for i, si := range shares {
			num, den := byte(1), byte(1)
			for j, sj := range shares {
				if i == j {
					continue
				}
				num = mul(num, sj.X)
				den = mul(den, si.X^sj.X)
			}
			acc ^= mul(si.Y[b], div(num, den))
		}
		secret[b] = acc
	}
	return secret, nil
}

// eval computes the polynomial at x with Horner's rule.
func eval(coeffs []byte, x byte) byte {
	var y byte
	for i := len(coeffs) - 1; i >= 0; i-- {
		y = mul(y, x) ^ coeffs[i]
	}
	return y
}

// mul multiplies in GF(2^8) with the AES polynomial x^8+x^4+x^3+x+1.
// Constant time: no branches or table lookups on secret data.
func mul(a, b byte) byte {
	var p byte
	for range 8 {
		p ^= a & -(b & 1)
		hi := a >> 7
		a = a<<1 ^ 0x1b&-hi
		b >>= 1
	}
	return p
}

// div returns a / b using b^254 = b^-1.
func div(a, b byte) byte {
	inv := b
	for range 6 { // b^(2^7 - 2) built by squaring and multiplying
		inv = mul(inv, inv)
		inv = mul(inv, b)
	}
	inv = mul(inv, inv)
	return mul(a, inv)
}
