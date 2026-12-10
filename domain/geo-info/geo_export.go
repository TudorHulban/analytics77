package geoinfo

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"

	"github.com/shamaton/msgpack/v3"
)

type GeoIPExport struct {
	Data *GeoIP `json:"data" msgpack:"data"`
	IP   string `json:"ip" msgpack:"ip"`
}

func (info GeoIPExport) WriteBinaryJSONTo(w io.Writer) error {
	payload, errMarshal := msgpack.Marshal(info)
	if errMarshal != nil {
		return errMarshal
	}

	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload))) //nolint:gosec

	if _, err := w.Write(lenBuf[:]); err != nil { // Read the next N bytes as one complete record.
		return err
	}

	_, errWriteTo := w.Write(payload)

	return errWriteTo
}

func (info GeoIPExport) WriteTextJONTo(w io.Writer) error {
	payload, errMarshal := json.Marshal(info)
	if errMarshal != nil {
		return errMarshal
	}

	payload = append(payload, '\n')

	_, errWriteTo := w.Write(payload)

	return errWriteTo
}

func ReadGeoIPFrom(r io.Reader) (GeoIPExport, bool, error) {
	var lenBuf [4]byte

	_, errLen := io.ReadFull(r, lenBuf[:])
	if errors.Is(errLen, io.EOF) {
		return GeoIPExport{}, false, nil
	}

	if errLen != nil {
		return GeoIPExport{}, false, errLen
	}

	payload := make([]byte, binary.BigEndian.Uint32(lenBuf[:]))
	if _, errPayload := io.ReadFull(r, payload); errPayload != nil {
		return GeoIPExport{}, false, errPayload
	}

	var entry GeoIPExport

	if errUnmarshal := msgpack.Unmarshal(payload, &entry); errUnmarshal != nil {
		return GeoIPExport{}, false, errUnmarshal
	}

	return entry, true, nil
}
