package sstorage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/shamaton/msgpack/v3"
	"github.com/tudorhulban/analytics77/domain/analytics"
	"github.com/tudorhulban/hxerrors"
)

type GeoIPExport struct {
	Data *analytics.GeoIP `json:"data" msgpack:"data"`
	IP   string           `json:"ip" msgpack:"ip"`
}

func (f GeoIPExport) writeTo(w io.Writer) error {
	payload, errMarshal := msgpack.Marshal(f)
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

func readGeoIPFrom(r io.Reader) (GeoIPExport, bool, error) {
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

func (s *ServiceStorage) Export(fn func(entry GeoIPExport) error) error {
	if fn == nil {
		return hxerrors.ErrNilInput{
			InputName: "fn",
		}
	}

	return s.db.Fold(
		func(key []byte) error {
			ip := string(key)

			geoIPInfo, errGet := s.GetIPGeo(ip)
			if errGet != nil {
				return fmt.Errorf(
					"failed to read geoip for %s: %w",
					ip,
					errGet,
				)
			}

			return fn(
				GeoIPExport{
					IP:   ip,
					Data: geoIPInfo,
				},
			)
		},
	)
}
