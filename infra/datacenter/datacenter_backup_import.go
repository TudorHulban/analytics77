package datacenter

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/domain/registry"
	"github.com/tudorhulban/analytics77/domain/site"
)

type dcImportConfig struct {
	DefaultIANALocation  string          `json:"default_iana_location"`
	DefaultSiteToPresent site.SiteName   `json:"default_site_to_present"`
	SiteNames            []site.SiteName `json:"site_names"`
}

type siteImportData struct {
	loc     string
	version string
	lines   bytes.Buffer
}

func (dc *DataCenter) Import(r io.Reader) error {
	br := bufio.NewReader(r)

	cfg, err := readImportConfig(br)
	if err != nil {
		return err
	}

	imports, err := parseSiteImportLines(br)
	if err != nil {
		return err
	}

	registries, err := buildImportedRegistries(imports)
	if err != nil {
		return err
	}

	return dc.applyImportedDataCenter(cfg, imports, registries)
}

func readImportConfig(br *bufio.Reader) (dcImportConfig, error) {
	var cfg dcImportConfig

	raw, errReadJSON := readJSONObject(br)
	if errReadJSON != nil {
		return cfg,
			fmt.Errorf(
				"read config header: %w",
				errReadJSON,
			)
	}

	if errUnmarshal := json.Unmarshal(raw, &cfg); errUnmarshal != nil {
		return cfg,
			fmt.Errorf(
				"decode config header: %w",
				errUnmarshal,
			)
	}

	if cfg.DefaultIANALocation != "" {
		if _, errLoadLocation := time.LoadLocation(cfg.DefaultIANALocation); errLoadLocation != nil {
			return cfg,
				fmt.Errorf(
					"invalid default IANA location %q: %w",
					cfg.DefaultIANALocation,
					errLoadLocation,
				)
		}
	}

	return cfg, nil
}

func readJSONObject(br *bufio.Reader) ([]byte, error) {
	var buf bytes.Buffer

	depth := 0

	var inString, escaped, started bool

	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}

		if !started {
			if b == '{' {
				started = true
				depth = 1

				buf.WriteByte(b)
			}

			continue
		}

		buf.WriteByte(b)

		if escaped {
			escaped = false

			continue
		}

		if inString {
			if b == '\\' { //nolint:staticcheck
				escaped = true
			} else if b == '"' {
				inString = false
			}

			continue
		}

		switch b {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return buf.Bytes(), nil
			}
		}
	}
}

func parseSiteImportLines(r io.Reader) (map[site.SiteName]*siteImportData, error) {
	imports := make(map[site.SiteName]*siteImportData)

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if line == "" {
			continue
		}

		// Format: <siteName>|<ianaLocation>|<version>|<year>|...
		parts := strings.SplitN(line, domain.FieldSeparator, 4)
		if len(parts) < 4 {
			return nil,
				fmt.Errorf(
					"line %d: expected at least 4 fields, got %d", lineNum, len(parts),
				)
		}

		siteName := site.SiteName(parts[0])
		ianaLoc := parts[1]
		version := parts[2]
		bucketTail := parts[3]

		if ianaLoc != "" {
			if _, err := time.LoadLocation(ianaLoc); err != nil {
				return nil,
					fmt.Errorf(
						"line %d: invalid IANA location %q: %w", lineNum, ianaLoc, err,
					)
			}
		}

		imp := imports[siteName]
		if imp == nil {
			imp = &siteImportData{loc: ianaLoc, version: version}
			imports[siteName] = imp
		} else if ianaLoc != "" {
			imp.loc = ianaLoc
		}

		imp.lines.WriteString(version)
		imp.lines.WriteString(domain.FieldSeparator)
		imp.lines.WriteString(bucketTail)
		imp.lines.WriteByte('\n')
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan import lines: %w", err)
	}

	return imports, nil
}

func buildImportedRegistries(imports map[site.SiteName]*siteImportData) (map[site.SiteName]*registry.Registry, error) {
	built := make(map[site.SiteName]*registry.Registry, len(imports))

	for name, imp := range imports {
		reg, errCr := registry.NewRegistryFromExport(
			&registry.ParamsNewRegistryFromExport{
				SiteName: "",
				Version:  imp.version,
			},
			&imp.lines,
		)
		if errCr != nil {
			return nil,
				fmt.Errorf(
					"import registry for %s: %w",

					name,
					errCr,
				)
		}

		built[name] = reg
	}

	return built, nil
}

func (dc *DataCenter) applyImportedDataCenter(cfg dcImportConfig, imports map[site.SiteName]*siteImportData, registries map[site.SiteName]*registry.Registry) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	dc.DefaultIANALocation = cfg.DefaultIANALocation
	dc.DefaultSiteToPresent = cfg.DefaultSiteToPresent

	if dc.data == nil {
		dc.data = make(map[site.SiteName]*DCSite)
	}

	for _, siteName := range cfg.SiteNames {
		if err := dc.ensureImportedSite(siteName, imports[siteName]); err != nil {
			return err
		}
	}

	for siteName, reg := range registries {
		if err := dc.ensureImportedSite(siteName, imports[siteName]); err != nil {
			return err
		}

		dc.data[siteName].Data = reg
	}

	return nil
}

func (dc *DataCenter) ensureImportedSite(siteName site.SiteName, imp *siteImportData) error {
	if _, exists := dc.data[siteName]; !exists {
		if err := dc.AddSite(site.Site{Name: siteName}); err != nil {
			return err
		}
	}

	if imp != nil && imp.loc != "" {
		dc.data[siteName].Site.SiteLocation = imp.loc
	}

	return nil
}
