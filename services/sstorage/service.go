package sstorage

import (
	"errors"
	"fmt"
	"os"

	"github.com/prologic/bitcask"
	"github.com/shamaton/msgpack/v3"
	geoinfo "github.com/tudorhulban/analytics77/domain/geo-info"
	"github.com/tudorhulban/hxerrors"
)

// TODO: add capability of persisting the datacenter as backup to storage.
type ServiceStorage struct {
	db *bitcask.Bitcask
}

func NewServiceStorage(path string) (*ServiceStorage, error) {
	if len(path) == 0 {
		return nil,
			hxerrors.ErrNilInput{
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

func (s *ServiceStorage) PutGeoIP(ip string, valueGeoIP *geoinfo.GeoIP) error {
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

func (s *ServiceStorage) GetIPGeo(ip string) (*geoinfo.GeoIP, error) {
	key := []byte(ip)

	dbValue, errGet := s.db.Get(key)
	if errGet != nil {
		if errGet == bitcask.ErrKeyNotFound {
			return nil,
				ErrIPNotFound
		}

		return nil, errGet
	}

	var result geoinfo.GeoIP

	if errUnmarshal := msgpack.Unmarshal(dbValue, &result); errUnmarshal != nil {
		return nil,
			errUnmarshal
	}

	return &result, nil
}
