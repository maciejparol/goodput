package useragent

import "testing"

func TestParse(t *testing.T) {
	tests := map[string]Agent{
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36":                   {"Mac", "Chrome", "143"},
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Mobile/15E148 Safari/604.1": {"iPhone", "Safari", "26"},
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/143.0.1 Mobile/15E148 Safari/604.1": {
			"iPhone", "Chrome", "143",
		},
		"Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/29.0 Chrome/136.0.0.0 Mobile Safari/537.36": {
			"Android", "Samsung Internet", "29",
		},
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0": {
			"Windows", "Edge", "143",
		},
		"Mozilla/5.0 (X11; Linux x86_64; rv:145.0) Gecko/20100101 Firefox/145.0": {"Linux", "Firefox", "145"},
		"Goodput (Linux; arm64) 1.2.0":                                           {"Linux", "Goodput", ""},
		"curl/8.17.0":                                                            {},
		"Firefox/":                                                               {Browser: "Firefox"},
	}
	for header, want := range tests {
		if got := Parse(header); got != want {
			t.Errorf("%s: got %+v, want %+v", header, got, want)
		}
	}
}

func TestBrowserVersion(t *testing.T) {
	tests := map[Agent]string{
		{Browser: "Chrome", Version: "143"}: "Chrome 143",
		{Browser: "Firefox"}:                "Firefox",
		{System: "Linux"}:                   "",
	}
	for agent, want := range tests {
		if got := agent.BrowserVersion(); got != want {
			t.Errorf("%+v: got %q, want %q", agent, got, want)
		}
	}
}
