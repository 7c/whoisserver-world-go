package whoisworld

import (
	"errors"
	"strings"
)

// This is a faithful port of the userland `punycode` npm module (v2.3.1) that
// the TypeScript package depends on — NOT golang.org/x/net/idna. The two differ
// in validation strictness, and matching the npm module's exact accept/reject
// (and decode-error) behavior is what keeps IDN parsing bug-for-bug compatible.
//
// Reference: RFC 3492 (Bootstring / Punycode).

const (
	pyBase        = 36
	pyTMin        = 1
	pyTMax        = 26
	pySkew        = 38
	pyDamp        = 700
	pyInitialBias = 72
	pyInitialN    = 128 // 0x80
	pyDelimiter   = '-'
	pyMaxInt      = 2147483647 // 0x7FFFFFFF, matches JS's 32-bit ceiling
)

var (
	errPunyOverflow = errors.New("punycode: overflow, input needs wider integers to process")
	errPunyNotBasic = errors.New("punycode: illegal input >= 0x80 (not a basic code point)")
	errPunyInvalid  = errors.New("punycode: invalid input")
)

// hasNonASCII reports whether s contains any code point above U+007F.
// Mirrors the npm module's regexNonASCII = /[^\0-\x7F]/.
func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > 0x7F {
			return true
		}
	}
	return false
}

// basicToDigit converts a basic code point into a digit in [0, base), or base
// if the code point does not represent a value.
func basicToDigit(cp rune) int {
	switch {
	case cp >= 0x30 && cp < 0x3A: // '0'..'9'
		return 26 + int(cp-0x30)
	case cp >= 0x41 && cp < 0x5B: // 'A'..'Z'
		return int(cp - 0x41)
	case cp >= 0x61 && cp < 0x7B: // 'a'..'z'
		return int(cp - 0x61)
	}
	return pyBase
}

// digitToBasic converts a digit into a basic code point. flag selects upper-case
// (non-zero) vs lower-case form; the encoder only ever passes flag == 0.
func digitToBasic(digit int, flag int) rune {
	b := 0
	if digit < 26 {
		b = 1
	}
	f := 0
	if flag != 0 {
		f = 1
	}
	return rune(digit + 22 + 75*b - (f << 5))
}

// adapt is the bias adaptation function from RFC 3492 section 3.4.
func adapt(delta, numPoints int, firstTime bool) int {
	if firstTime {
		delta = delta / pyDamp
	} else {
		delta = delta >> 1
	}
	delta += delta / numPoints
	k := 0
	for ; delta > ((pyBase-pyTMin)*pyTMax)>>1; k += pyBase {
		delta = delta / (pyBase - pyTMin)
	}
	return k + (pyBase-pyTMin+1)*delta/(delta+pySkew)
}

// punyDecode converts a Punycode (ASCII-only) string to a Unicode string.
func punyDecode(input string) (string, error) {
	in := []rune(input)
	inputLength := len(in)
	output := make([]rune, 0, inputLength)

	i := 0
	n := pyInitialN
	bias := pyInitialBias

	// `basic` is the number of input code points before the last delimiter,
	// or 0 if there is none.
	basic := -1
	for j := inputLength - 1; j >= 0; j-- {
		if in[j] == pyDelimiter {
			basic = j
			break
		}
	}
	if basic < 0 {
		basic = 0
	}

	for j := 0; j < basic; j++ {
		if in[j] >= 0x80 {
			return "", errPunyNotBasic
		}
		output = append(output, in[j])
	}

	index := 0
	if basic > 0 {
		index = basic + 1
	}

	for index < inputLength {
		oldi := i
		w := 1
		for k := pyBase; ; k += pyBase {
			if index >= inputLength {
				return "", errPunyInvalid
			}
			digit := basicToDigit(in[index])
			index++
			if digit >= pyBase {
				return "", errPunyInvalid
			}
			if digit > (pyMaxInt-i)/w {
				return "", errPunyOverflow
			}
			i += digit * w
			var t int
			switch {
			case k <= bias:
				t = pyTMin
			case k >= bias+pyTMax:
				t = pyTMax
			default:
				t = k - bias
			}
			if digit < t {
				break
			}
			baseMinusT := pyBase - t
			if w > pyMaxInt/baseMinusT {
				return "", errPunyOverflow
			}
			w *= baseMinusT
		}

		out := len(output) + 1
		bias = adapt(i-oldi, out, oldi == 0)

		if i/out > pyMaxInt-n {
			return "", errPunyOverflow
		}
		n += i / out
		i %= out

		// Insert n at position i of the output, then advance i.
		output = append(output, 0)
		copy(output[i+1:], output[i:])
		output[i] = rune(n)
		i++
	}

	return string(output), nil
}

// punyEncode converts a Unicode string to a Punycode (ASCII-only) string.
func punyEncode(input string) (string, error) {
	in := []rune(input)
	inputLength := len(in)
	var output []rune

	n := pyInitialN
	delta := 0
	bias := pyInitialBias

	for _, cp := range in {
		if cp < 0x80 {
			output = append(output, cp)
		}
	}

	basicLength := len(output)
	handledCPCount := basicLength

	if basicLength > 0 {
		output = append(output, pyDelimiter)
	}

	for handledCPCount < inputLength {
		m := pyMaxInt
		for _, cp := range in {
			if int(cp) >= n && int(cp) < m {
				m = int(cp)
			}
		}

		handledCPCountPlusOne := handledCPCount + 1
		if m-n > (pyMaxInt-delta)/handledCPCountPlusOne {
			return "", errPunyOverflow
		}

		delta += (m - n) * handledCPCountPlusOne
		n = m

		for _, cp := range in {
			if int(cp) < n {
				delta++
				if delta > pyMaxInt {
					return "", errPunyOverflow
				}
			}
			if int(cp) == n {
				q := delta
				for k := pyBase; ; k += pyBase {
					var t int
					switch {
					case k <= bias:
						t = pyTMin
					case k >= bias+pyTMax:
						t = pyTMax
					default:
						t = k - bias
					}
					if q < t {
						break
					}
					qMinusT := q - t
					baseMinusT := pyBase - t
					output = append(output, digitToBasic(t+qMinusT%baseMinusT, 0))
					q = qMinusT / baseMinusT
				}
				output = append(output, digitToBasic(q, 0))
				bias = adapt(delta, handledCPCountPlusOne, handledCPCount == basicLength)
				delta = 0
				handledCPCount++
			}
		}

		delta++
		n++
	}

	return string(output), nil
}

// pyMapDomain applies callback to each label of a domain (or email address),
// mirroring the npm module's mapDomain: split on '@', normalize the four RFC
// 3490 separators to '.', then map each label.
func pyMapDomain(domain string, callback func(string) (string, error)) (string, error) {
	result := ""
	parts := strings.Split(domain, "@")
	if len(parts) > 1 {
		result = parts[0] + "@"
		domain = parts[1]
	}
	domain = strings.Map(func(r rune) rune {
		switch r {
		case '。', '．', '｡':
			return '.'
		}
		return r
	}, domain)

	labels := strings.Split(domain, ".")
	for i, label := range labels {
		mapped, err := callback(label)
		if err != nil {
			return "", err
		}
		labels[i] = mapped
	}
	return result + strings.Join(labels, "."), nil
}

// punycodeToASCII converts a Unicode domain name to Punycode. Only non-ASCII
// labels are encoded; ASCII labels pass through unchanged.
func punycodeToASCII(input string) (string, error) {
	return pyMapDomain(input, func(label string) (string, error) {
		if hasNonASCII(label) {
			encoded, err := punyEncode(label)
			if err != nil {
				return "", err
			}
			return "xn--" + encoded, nil
		}
		return label, nil
	})
}

// punycodeToUnicode converts a Punycode domain name to Unicode. Only xn--
// prefixed labels are decoded; decode errors propagate (this is what rejects
// malformed IDN labels such as "xn---p1ai").
func punycodeToUnicode(input string) (string, error) {
	return pyMapDomain(input, func(label string) (string, error) {
		if strings.HasPrefix(label, "xn--") {
			return punyDecode(strings.ToLower(label[4:]))
		}
		return label, nil
	})
}
