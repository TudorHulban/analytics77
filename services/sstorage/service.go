package sstorage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/prologic/bitcask"
	"github.com/shamaton/msgpack/v3"
	"github.com/tudorhulban/analytics77/domain/analytics"
	"github.com/tudorhulban/hxerrors"
)

type ServiceStorage struct {
	db *bitcask.Bitcask
}

func NewServiceStorage(path string) (*ServiceStorage, error) {
	if len(path) == 0 {
		return nil, hxerrors.ErrNilInput{
			InputName: "path",
		}
	}

	// check if path exists
	// if path does not exist create it
	info, errStat := os.Stat(path)
	if errStat != nil {
		if !errors.Is(errStat, os.ErrNotExist) {
			return nil,
				errStat
		}

		if errMkdir := os.MkdirAll(path, 0o750); errMkdir != nil {
			return nil,
				errMkdir
		}
	} else if !info.IsDir() {
		return nil,
			fmt.Errorf(
				"storage path %q exists and is not a directory",
				path,
			)
	}

	db, errCrBitcaskDB := bitcask.Open(path)
	if errCrBitcaskDB != nil {
		return nil,
			errCrBitcaskDB
	}

	return &ServiceStorage{
			db: db,
		},
		nil
}

func (s *ServiceStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}

	return nil
}

func (s *ServiceStorage) PutGeoIP(ip string, valueGeoIP *analytics.GeoIP) error {
	if len(ip) == 0 {
		return hxerrors.ErrNilInput{
			InputName: "ip",
		}
	}

	if valueGeoIP == nil {
		return hxerrors.ErrNilInput{
			InputName: "valueGeoIP",
		}
	}

	raw, errMarshal := msgpack.Marshal(valueGeoIP)
	if errMarshal != nil {
		return errMarshal
	}

	return s.db.Put([]byte(ip), raw)
}

func (s *ServiceStorage) ImportGeoIP(entries []GeoIPExport) error {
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

func (s *ServiceStorage) LoadGeoIP(r io.Reader) error {
	if r == nil {
		return hxerrors.ErrNilInput{
			InputName: "r",
		}
	}

	var lenBuf [4]byte

	for ix := 0; ; ix++ {
		_, errLen := io.ReadFull(r, lenBuf[:])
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

		if _, errPayload := io.ReadFull(r, payload); errPayload != nil {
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

func (s *ServiceStorage) GetIPGeo(ip string) (*analytics.GeoIP, error) {
	key := []byte(ip)

	dbValue, errGet := s.db.Get(key)
	if errGet != nil {
		if errGet == bitcask.ErrKeyNotFound {
			return nil,
				ErrIPNotFound
		}

		return nil, errGet
	}

	var result analytics.GeoIP

	if errUnmarshal := msgpack.Unmarshal(dbValue, &result); errUnmarshal != nil {
		return nil,
			errUnmarshal
	}

	return &result, nil
}
