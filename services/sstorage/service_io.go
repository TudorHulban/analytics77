package sstorage

import (
	"encoding/binary"
	"encoding/json"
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

func (info GeoIPExport) writeBinaryTo(w io.Writer) error {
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

func (info GeoIPExport) writeTextTo(w io.Writer) error {
	payload, errMarshal := json.Marshal(info)
	if errMarshal != nil {
		return errMarshal
	}

	payload = append(payload, '\n')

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

func (s *ServiceStorage) Import(entries []GeoIPExport) error {
	for ix, entry := range entries {
		if len(entry.IP) == 0 {
			return fmt.Errorf(
				"entry at index %d has empty IP: %w",
				ix,
				hxerrors.ErrNilInput{
					InputName: "IP",
				},
			)
		}

		if entry.Data == nil {
			return fmt.Errorf(
				"entry for IP %q has nil Data: %w",
				entry.IP,
				hxerrors.ErrNilInput{
					InputName: "Data",
				},
			)
		}

		if errPut := s.PutGeoIP(entry.IP, entry.Data); errPut != nil {
			return fmt.Errorf(
				"failed to import IP %q: %w",
				entry.IP,
				errPut,
			)
		}
	}

	return nil
}

func (s *ServiceStorage) LoadGeoIP(reader io.Reader) error {
	if reader == nil {
		return hxerrors.ErrNilInput{
			InputName: "reader",
		}
	}

	var lenBuf [4]byte

	for ix := 0; ; ix++ {
		_, errLen := io.ReadFull(reader, lenBuf[:])
		if errors.Is(errLen, io.EOF) {
			return nil
		}

		if errLen != nil {
			return fmt.Errorf(
				"failed to read record length at index %d: %w",
				ix,
				errLen,
			)
		}

		frameLen := binary.BigEndian.Uint32(lenBuf[:])
		payload := make([]byte, frameLen)

		if _, errPayload := io.ReadFull(reader, payload); errPayload != nil {
			return fmt.Errorf(
				"failed to read record payload at index %d: %w",
				ix,
				errPayload,
			)
		}

		var entry GeoIPExport

		if errUnmarshal := msgpack.Unmarshal(payload, &entry); errUnmarshal != nil {
			return fmt.Errorf(
				"failed to unmarshal entry at index %d: %w",
				ix,
				errUnmarshal,
			)
		}

		if len(entry.IP) == 0 {
			return fmt.Errorf(
				"entry at index %d has empty IP: %w",
				ix,
				hxerrors.ErrNilInput{
					InputName: "IP",
				},
			)
		}

		if entry.Data == nil {
			return fmt.Errorf(
				"entry for IP %q has nil Data: %w",
				entry.IP,
				hxerrors.ErrNilInput{
					InputName: "Data",
				},
			)
		}

		if errPut := s.PutGeoIP(entry.IP, entry.Data); errPut != nil {
			return fmt.Errorf(
				"failed to put geoip for %q: %w",
				entry.IP,
				errPut,
			)
		}
	}
}
