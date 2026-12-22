package server

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/useragent"
)

const (
	listPageSize       = 10
	exportPageSize     = 100
	maxUserAgentLength = 500
	maxNameLength      = 50
)

type namedResult struct {
	history.Result

	System  string `json:"system"`
	Browser string `json:"browser"`
}

type resultPage struct {
	Results []namedResult `json:"results"`
	Total   int           `json:"total"`
}

type finishedTest struct {
	history.Measurement

	Trace *history.Trace `json:"trace"`
	Name  string         `json:"name"`
}

func withNames(result history.Result) namedResult {
	agent := useragent.Parse(result.UserAgent)
	return namedResult{Result: result, System: agent.System, Browser: agent.BrowserVersion()}
}

func (s *Server) listResults(w http.ResponseWriter, r *http.Request) error {
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	page := history.Page{Limit: listPageSize}
	if before := r.URL.Query().Get("before"); before != "" {
		if page.Before, err = strconv.ParseInt(before, 10, 64); err != nil {
			return statusError{http.StatusBadRequest, "before is not a result's ID"}
		}
	}
	results, err := s.History.Results(r.Context(), viewer, page)
	if err != nil {
		return err
	}
	total, err := s.History.Count(r.Context(), viewer)
	if err != nil {
		return err
	}
	named := make([]namedResult, len(results))
	for i, result := range results {
		named[i] = withNames(result)
	}
	return writeJSON(w, http.StatusOK, resultPage{Results: named, Total: total})
}

func (s *Server) saveResult(w http.ResponseWriter, r *http.Request) error {
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	test, err := readJSON[finishedTest](w, r)
	if err != nil {
		return err
	}
	m := test.Measurement
	if min(m.Download, m.Upload, m.Ping, m.Jitter, m.DownloadPing, m.UploadPing) < 0 {
		return statusError{http.StatusBadRequest, "a measurement cannot be negative"}
	}
	if test.Trace != nil {
		if err := test.Trace.Validate(); err != nil {
			return statusError{http.StatusBadRequest, err.Error()}
		}
	}

	if test.Name != "" && !s.Auth.HasToken(r) {
		return statusError{http.StatusForbidden, "a name needs the server's GOODPUT_TOKEN"}
	}
	if utf8.RuneCountInString(test.Name) > maxNameLength {
		return statusError{http.StatusBadRequest, "the name is too long"}
	}

	if !s.Auth.MaySave(r) {
		return statusError{http.StatusTooManyRequests, "too many results from this address, try again in five minutes"}
	}

	result, err := s.History.Save(r.Context(), history.Client{
		Name:      test.Name,
		DeviceID:  viewer.DeviceID,
		Address:   s.Clients.Address(r).String(),
		UserAgent: r.UserAgent()[:min(len(r.UserAgent()), maxUserAgentLength)],
	}, m, test.Trace)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, withNames(result))
}

func (s *Server) getTrace(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return history.ErrNotFound
	}
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	trace, err := s.History.Trace(r.Context(), viewer, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, trace)
}

func (s *Server) deleteResult(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return history.ErrNotFound
	}
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	if err := s.History.Delete(r.Context(), viewer, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var csvHeader = []string{
	"time", "system", "browser", "address",
	"download_mbps", "upload_mbps",
	"ping_ms", "jitter_ms", "download_ping_ms", "upload_ping_ms", "name",
}

func (s *Server) exportResults(w http.ResponseWriter, r *http.Request) error {
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	page := history.Page{Limit: exportPageSize}
	results, err := s.History.Results(r.Context(), viewer, page)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="goodput.csv"`)

	out := csv.NewWriter(w)
	_ = out.Write(csvHeader)
	for {
		for _, result := range results {
			_ = out.Write(csvRecord(result))
		}
		out.Flush()
		if out.Error() != nil || len(results) < page.Limit {
			return nil //nolint:nilerr // client gone
		}

		page.Before = results[len(results)-1].ID
		if results, err = s.History.Results(r.Context(), viewer, page); err != nil {
			s.logFailure(r, err)
			panic(http.ErrAbortHandler)
		}
	}
}

func csvRecord(result history.Result) []string {
	named := withNames(result)
	number := func(value float64) string { return strconv.FormatFloat(value, 'f', 2, 64) }
	return []string{
		named.CreatedAt.Format(time.RFC3339),
		named.System,
		named.Browser,
		named.Address,
		number(named.Download / 1e6),
		number(named.Upload / 1e6),
		number(named.Ping),
		number(named.Jitter),
		number(named.DownloadPing),
		number(named.UploadPing),
		named.Name,
	}
}
