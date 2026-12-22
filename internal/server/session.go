package server

import (
	"crypto/rand"
	"errors"
	"net/http"

	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/history"
)

const (
	deviceCookie   = "goodput_device"
	deviceLifetime = 400 * 24 * 60 * 60
)

type session struct {
	SignedIn      bool   `json:"signedIn"`
	HasPassword   bool   `json:"hasPassword"`
	TokenAccepted bool   `json:"tokenAccepted"`
	Version       string `json:"version"`
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) error {
	viewer, err := s.viewer(w, r)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, session{
		SignedIn:      viewer.SeesAll,
		HasPassword:   s.Auth.HasPassword(),
		TokenAccepted: s.Auth.HasToken(r),
		Version:       s.Version,
	})
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request) error {
	credentials, err := readJSON[struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}](w, r)
	if err != nil {
		return err
	}

	err = s.Auth.SignIn(w, r, credentials.Username, credentials.Password)
	switch {
	case errors.Is(err, auth.ErrWrongCredentials):
		s.Log.WarnContext(r.Context(), "sign-in refused", "address", s.Clients.Address(r))
		return statusError{http.StatusUnauthorized, err.Error()}
	case errors.Is(err, auth.ErrTooManyAttempts):
		return statusError{http.StatusTooManyRequests, err.Error()}
	case err != nil:
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request) error {
	if err := s.Auth.SignOut(w, r); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) viewer(w http.ResponseWriter, r *http.Request) (history.Viewer, error) {
	signedIn, err := s.Auth.SignedIn(r)
	if err != nil {
		return history.Viewer{}, err
	}

	id := rand.Text()
	if cookie, err := r.Cookie(deviceCookie); err == nil && len(cookie.Value) == len(id) {
		id = cookie.Value
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure only on HTTPS
		Name:     deviceCookie,
		Value:    id,
		Path:     "/",
		MaxAge:   deviceLifetime,
		HttpOnly: true,
		Secure:   clientip.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	return history.Viewer{DeviceID: id, SeesAll: signedIn}, nil
}
