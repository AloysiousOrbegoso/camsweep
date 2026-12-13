package discover

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"unicode/utf8"
)

// decodeXML reads an XML reply from a device. Cheap devices often send text that
// is not UTF-8, sometimes without saying so. Losing an accented or Chinese name
// is acceptable; losing the whole reply, and the model and type in it, is not.
func decodeXML[T any](data []byte) (T, error) {
	v, err := decodeXMLOnce[T](data)
	if err != nil {
		// Bytes that are not UTF-8 become U+FFFD; markup and ASCII text survive.
		v, err = decodeXMLOnce[T](bytes.ToValidUTF8(data, []byte("�")))
	}
	return v, err
}

func decodeXMLOnce[T any](data []byte) (T, error) {
	var v T
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.CharsetReader = charsetReader
	err := dec.Decode(&v)
	return v, err
}

// charsetReader converts a declared encoding to UTF-8. Latin-1 and its relatives
// are converted byte for byte; any other encoding keeps only what is valid UTF-8.
// It never refuses an encoding, as that would drop the reply.
func charsetReader(label string, in io.Reader) (io.Reader, error) {
	b, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(label) {
	case "iso-8859-1", "iso_8859-1", "latin1", "l1", "us-ascii", "windows-1252", "cp1252":
		// Some devices declare Latin-1 but send UTF-8, so valid UTF-8 is kept.
		if !utf8.Valid(b) {
			runes := make([]rune, len(b))
			for i, c := range b {
				runes[i] = rune(c)
			}
			return strings.NewReader(string(runes)), nil
		}
	}
	return bytes.NewReader(bytes.ToValidUTF8(b, []byte("�"))), nil
}
