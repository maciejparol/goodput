package useragent

import "strings"

type Agent struct {
	System  string
	Browser string
	Version string
}

var (
	systems = []struct{ token, name string }{
		{"iPhone", "iPhone"},
		{"iPad", "iPad"},
		{"Android", "Android"},
		{"CrOS", "ChromeOS"},
		{"Windows", "Windows"},
		{"Macintosh", "Mac"},
		{"Linux", "Linux"},
	}
	browsers = []struct{ token, name string }{
		{"Goodput ", "Goodput"},
		{"Edg/", "Edge"},
		{"EdgA/", "Edge"},
		{"EdgiOS/", "Edge"},
		{"OPR/", "Opera"},
		{"SamsungBrowser/", "Samsung Internet"},
		{"Firefox/", "Firefox"},
		{"FxiOS/", "Firefox"},
		{"CriOS/", "Chrome"},
		{"Chrome/", "Chrome"},
		{"Version/", "Safari"},
	}
)

func Parse(header string) Agent {
	var agent Agent
	for _, system := range systems {
		if strings.Contains(header, system.token) {
			agent.System = system.name
			break
		}
	}
	for _, browser := range browsers {
		if _, rest, found := strings.Cut(header, browser.token); found {
			agent.Browser = browser.name
			agent.Version = leadingDigits(rest)
			break
		}
	}
	return agent
}

func (a Agent) BrowserVersion() string {
	return strings.TrimSpace(a.Browser + " " + a.Version)
}

func leadingDigits(text string) string {
	for i, char := range text {
		if char < '0' || char > '9' {
			return text[:i]
		}
	}
	return text
}
