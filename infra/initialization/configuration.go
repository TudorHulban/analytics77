package initialization

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/helpers"
	"github.com/tudorhulban/hxerrors"
)

type Configuration struct {
	PortRPC  string
	PortHTTP string

	PathLogFile string
	PathStorage string

	DefaultIANALocation string

	Sites []*site.Site
}

func NewConfiguration(rawConfig map[string]any) (*Configuration, error) {
	server, exists := rawConfig["server"].(map[string]any)
	if !exists {
		return nil,
			errors.New(
				"invalid or missing server configuration",
			)
	}

	// Go defaults JSON numbers to float64.
	// Type assertions return the zero-value (empty string / 0) if they fail.
	portRPC, couldCastPortRPC := server[cmd.PortRPC].(float64)
	if !couldCastPortRPC {
		return nil,
			fmt.Errorf(
				"invalid port RPC as %v",
				server[cmd.PortRPC],
			)
	}

	portHTTP, couldCastPortHTTP := server[cmd.PortHTTP].(float64)
	if !couldCastPortHTTP {
		return nil,
			fmt.Errorf(
				"invalid port HTTP as %v",
				server[cmd.PortHTTP],
			)
	}

	nameLogfile, couldCastNameLogfile := server[cmd.PathLogFile].(string)
	if !couldCastNameLogfile {
		return nil,
			fmt.Errorf(
				"invalid name log file as %v",
				server[cmd.PathLogFile],
			)
	}

	pathStorage, couldCastPathStorage := server[cmd.PathStorage].(string)
	if !couldCastPathStorage {
		return nil,
			fmt.Errorf(
				"invalid name path storage as %v",
				server[cmd.PathStorage],
			)
	}

	initialization, exists := rawConfig[cmd.SectionInitialization].(map[string]any)
	if !exists {
		return nil,
			errors.New(
				"invalid or missing initialization section",
			)
	}

	defaults, exists := initialization["defaults"].(map[string]any)
	if !exists {
		return nil,
			errors.New("invalid or missing defaults section")
	}

	defaultIANALocation, couldCastIANALocation := defaults[cmd.DefaultIANALocation].(string)
	if !couldCastIANALocation {
		return nil,
			fmt.Errorf(
				"invalid IANA Location as %v",
				server[cmd.DefaultIANALocation],
			)
	}

	rawSites, exists := initialization["sites"].([]any)
	if !exists {
		return nil,
			errors.New("invalid or missing sites configuration")
	}

	var sites []*site.Site

	for _, rawSite := range rawSites {
		siteMap, ok := rawSite.(map[string]any)
		if !ok {
			return nil,
				errors.New("invalid site entry format")
		}

		// fmt.Println(siteMap)

		item, _, errCr := site.NewSite(siteMap)
		if errCr != nil {
			return nil, errCr
		}

		sites = append(sites, item)
	}

	return &Configuration{
			PortRPC:  strconv.Itoa(int(portRPC)),
			PortHTTP: strconv.Itoa(int(portHTTP)),

			PathStorage: pathStorage,
			PathLogFile: nameLogfile,

			DefaultIANALocation: defaultIANALocation,

			Sites: sites,
		},
		nil
}

// String implements the fmt.Stringer interface for configuration.
func (c *Configuration) String() string {
	if c == nil {
		return "<nil configuration>"
	}

	var sb strings.Builder
	sb.Grow(512) // Pre-allocate for better performance

	sb.WriteString("Configuration {\n")
	fmt.Fprintf(&sb, "  portRPC: %s\n", c.PortRPC)
	fmt.Fprintf(&sb, "  portHTTP: %s\n", c.PortHTTP)
	fmt.Fprintf(&sb, "  nameLogfile: %s\n", c.PathLogFile)

	sb.WriteString("  sites: [\n")

	for ix, item := range c.Sites {
		if len(item.Name) == 0 {
			sb.WriteString("    <nil site>,\n")

			continue
		}

		fmt.Fprintf(&sb, "    [%d] Site {\n", ix)
		fmt.Fprintf(&sb, "      name: %s\n", item.Name)
		fmt.Fprintf(&sb, "      IANA Location: %s\n", item.SiteLocation)

		sb.WriteString("    },\n")
	}

	sb.WriteString("  ]\n")
	sb.WriteString("}")

	return sb.String()
}

func GetConfigurationRaw(path string) map[string]any {
	result, errParse := helpers.ParseJSONFile(path)
	if errParse != nil {
		log.Printf(
			"configuration error: %s",
			errParse.Error(),
		)

		os.Exit(hxerrors.OSExitForConfigurationIssues)
	}

	return result
}
