package shared

import (
	"net/http"
	"strings"

	"github.com/tudorhulban/analytics77/domain"
)

func getOS(headers http.Header) domain.OS {
	platform := headers.Get("Sec-Ch-Ua-Platform")
	if len(platform) >= 2 && platform[0] == '"' && platform[len(platform)-1] == '"' {
		platform = platform[1 : len(platform)-1]
	}

	switch platform {
	case "Windows":
		return domain.Windows

	case "macOS", "MacOS":
		return domain.MacOS

	case "Linux":
		return domain.Linux

	case "Android":
		return domain.Android

	case "iOS":
		return domain.IOS
	}

	ua := headers.Get("User-Agent")

	switch {
	case strings.Contains(ua, "Android"):
		return domain.Android

	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"), strings.Contains(ua, "iPod"):
		return domain.IOS

	case strings.Contains(ua, "Windows"):
		return domain.Windows

	case strings.Contains(ua, "Macintosh"), strings.Contains(ua, "Mac OS X"):
		return domain.MacOS

	case strings.Contains(ua, "Linux"), strings.Contains(ua, "X11"):
		return domain.Linux

	default:
		return 0
	}
}
