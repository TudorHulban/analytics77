package shared

import (
	"strings"

	"github.com/tudorhulban/analytics77/domain"
)

func getBrowser(userAgentClientHints, userAgent []string) domain.Browser {
	var extractFrom string

	if len(userAgentClientHints) > 0 {
		extractFrom = userAgentClientHints[0]
	} else if len(userAgent) > 0 {
		extractFrom = userAgent[0]
	} else {
		return 0
	}

	switch {
	case strings.Contains(extractFrom, "CriOS"):
		return domain.Chrome

	case strings.Contains(extractFrom, "Safari") && !strings.Contains(extractFrom, "Chrome"):
		return domain.Safari

	case strings.Contains(extractFrom, "Edg"):
		return domain.Edge

	case strings.Contains(extractFrom, "Firefox"):
		return domain.Firefox

	case strings.Contains(extractFrom, "Brave"):
		return domain.Brave

	case strings.Contains(extractFrom, "Chrome"):
		return domain.Chrome

	default:
		return 0
	}
}
