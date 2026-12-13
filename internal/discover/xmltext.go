package discover

import (
	"bufio"
	"encoding/xml"
	"io"
	"regexp"
	"unicode/utf8"
)

// newXMLDecoder reads an XML reply from a device. Cheap devices often send text
// that is not UTF-8, sometimes without saying so. Losing an accented or Chinese
// name is acceptable; losing the whole reply, and the model and type in it, is
// not. The input is converted as it arrives, so a device that keeps the
// connection open after the document does not delay the result.
func newXMLDecoder(r io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(&utf8Reader{in: bufio.NewReader(r)})
	dec.Strict = false
	// utf8Reader has already converted the text, whatever encoding it declares.
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	return dec
}

var latin1Declaration = regexp.MustCompile(
	`(?i)^(?:\x{FEFF})?<\?xml[^>]*encoding\s*=\s*["'](?:iso[-_]8859-1|latin1|l1|us-ascii|windows-1252|cp1252)["']`)

// utf8Reader turns every byte that is not valid UTF-8 into a character: the
// Latin-1 one if the document declares Latin-1 or a relative, else U+FFFD.
// Valid UTF-8 is kept even then, as some devices declare the wrong encoding.
type utf8Reader struct {
	in      *bufio.Reader
	head    []byte // start of the document, which holds the declaration
	pending []byte // converted bytes not yet returned
}

func (u *utf8Reader) Read(p []byte) (int, error) {
	// Wait for the first character only; after it, take what has already arrived.
	for len(u.pending) < len(p) && (len(u.pending) == 0 || u.in.Buffered() > 0) {
		r, size, err := u.in.ReadRune()
		if err != nil {
			if len(u.pending) == 0 {
				return 0, err
			}
			break
		}
		if r == utf8.RuneError && size == 1 && latin1Declaration.Match(u.head) {
			// Neither call can fail straight after ReadRune.
			_ = u.in.UnreadRune()
			b, _ := u.in.ReadByte()
			r = rune(b)
		}
		u.pending = utf8.AppendRune(u.pending, r)
		if len(u.head) < 128 {
			u.head = utf8.AppendRune(u.head, r)
		}
	}
	n := copy(p, u.pending)
	u.pending = u.pending[n:]
	return n, nil
}
