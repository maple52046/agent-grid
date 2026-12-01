package httpapi

import (
	"net/http"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	var req wire.LoginRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if !s.login.allow(clientIP(r) + "|" + req.Username) {
		writeErr(w, s.cfg.Log, problem.New(problem.KindBusy, "too_many_attempts", "too many sign-in attempts; try again in a minute"))
		return
	}
	token, u, err := s.cfg.Accounts.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.setSessionCookie(w, r, token)
	writeJSON(w, http.StatusOK, meWire(u, ""))
}

func (s *Server) signupHandler(w http.ResponseWriter, r *http.Request) {
	if !s.signup.allow(clientIP(r)) {
		writeErr(w, s.cfg.Log, problem.New(problem.KindBusy, "too_many_attempts", "too many sign-ups from this address; try again later"))
		return
	}
	var req wire.SignupRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	token, u, err := s.cfg.Accounts.SignUp(r.Context(), accounts.NewUser{Username: req.Username, Password: req.Password, DisplayName: req.DisplayName})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.setSessionCookie(w, r, token)
	writeJSON(w, http.StatusCreated, meWire(u, ""))
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   seconds(s.cfg.SessionTTL),
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) dismissPasswordSuggestion(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Accounts.DismissPasswordSuggestion(r.Context(), p); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) signupSettings(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	pol, err := s.cfg.Accounts.AdminSignupPolicy(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, signupWire(pol))
}

func (s *Server) setSignup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.SetSignupRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	pol, err := s.cfg.Accounts.SetSignup(r.Context(), p, req.Enabled)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.cfg.Log.Info("self sign-up changed", "enabled", pol.Enabled, "by", p.Username)
	writeJSON(w, http.StatusOK, signupWire(pol))
}

func (s *Server) resetSignup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	pol, err := s.cfg.Accounts.ResetSignup(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.cfg.Log.Info("self sign-up reset to the deployment default", "enabled", pol.Enabled, "by", p.Username)
	writeJSON(w, http.StatusOK, signupWire(pol))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
		if err := s.cfg.Accounts.Logout(r.Context(), c.Value); err != nil {
			writeErr(w, s.cfg.Log, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	u, err := s.cfg.Accounts.Me(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, meWire(u, p.ClientID))
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.UpdateProfileRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	u, err := s.cfg.Accounts.UpdateProfile(r.Context(), p, req.DisplayName)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, userWire(u))
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.ChangePasswordRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if err := s.cfg.Accounts.ChangePassword(r.Context(), p, req.CurrentPassword, req.NewPassword); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	users, err := s.cfg.Accounts.ListUsers(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := struct {
		Users []wire.User `json:"users"`
	}{Users: make([]wire.User, 0, len(users))}
	for _, u := range users {
		out.Users = append(out.Users, userWire(u))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.CreateUserRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	u, err := s.cfg.Accounts.CreateUser(r.Context(), p, accounts.NewUser{Username: req.Username, Password: req.Password, DisplayName: req.DisplayName, Role: account.Role(req.Role)})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, userWire(u))
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.UpdateUserRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	patch := accounts.UserPatch{DisplayName: req.DisplayName, Disabled: req.Disabled}
	if req.Role != nil {
		role := account.Role(*req.Role)
		patch.Role = &role
	}
	u, err := s.cfg.Accounts.UpdateUser(r.Context(), p, r.PathValue("id"), patch)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, userWire(u))
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.SetPasswordRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if err := s.cfg.Accounts.ResetPassword(r.Context(), p, r.PathValue("id"), req.Password); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) startPairing(w http.ResponseWriter, r *http.Request) {
	if !s.pair.allow(clientIP(r)) {
		writeErr(w, s.cfg.Log, problem.New(problem.KindBusy, "too_many_attempts", "too many pairing requests; try again in a minute"))
		return
	}
	var req wire.StartPairingRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	start, err := s.cfg.Accounts.StartPairing(r.Context(), infoDomain(req.Client))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, wire.StartPairingResponse{
		PairingID:       start.ID,
		UserCode:        start.UserCode,
		DeviceSecret:    start.DeviceSecret,
		VerificationURL: "/pair?code=" + start.UserCode,
		ExpiresAt:       start.ExpiresAt,
		IntervalSeconds: seconds(start.Interval),
	})
}

func (s *Server) pollPairing(w http.ResponseWriter, r *http.Request) {
	var req wire.PollPairingRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	res, err := s.cfg.Accounts.PollPairing(r.Context(), r.PathValue("id"), req.DeviceSecret)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.PollPairingResponse{Status: string(res.Status)}
	if res.Credential.Credential != "" {
		out.Credential = &wire.Credential{ClientID: res.Credential.ClientID, Credential: res.Credential.Credential, Username: res.Credential.Username}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) pendingPairing(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	pr, err := s.cfg.Accounts.PendingPairing(r.Context(), p, r.PathValue("code"))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, wire.Pairing{UserCode: pr.UserCode, Client: infoWire(pr.Info), ExpiresAt: pr.ExpiresAt})
}

func (s *Server) decidePairing(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	var req wire.DecidePairingRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	pr, err := s.cfg.Accounts.DecidePairing(r.Context(), p, req.UserCode, req.Approve)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, wire.Pairing{UserCode: pr.UserCode, Client: infoWire(pr.Info), ExpiresAt: pr.ExpiresAt})
}

func (s *Server) createPairingToken(w http.ResponseWriter, r *http.Request) {
	p, ok := s.sessionAuth(w, r)
	if !ok {
		return
	}
	token, expires, err := s.cfg.Accounts.CreatePairingToken(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, wire.PairingToken{Token: token, ExpiresAt: expires})
}

func (s *Server) exchange(w http.ResponseWriter, r *http.Request) {
	var req wire.ExchangeRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if !s.login.allow(clientIP(r) + "|" + req.Username) {
		writeErr(w, s.cfg.Log, problem.New(problem.KindBusy, "too_many_attempts", "too many attempts; try again in a minute"))
		return
	}
	cred, err := s.cfg.Accounts.ExchangeCredential(r.Context(), accounts.Exchange{
		PairingToken: req.PairingToken,
		Username:     req.Username,
		Password:     req.Password,
		Info:         infoDomain(req.Client),
	})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, wire.Credential{ClientID: cred.ClientID, Credential: cred.Credential, Username: cred.Username, PasswordChangeSuggested: cred.PasswordChangeSuggested})
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	list, err := s.cfg.Accounts.ListClients(r.Context(), p)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.ClientList{Clients: make([]wire.Client, 0, len(list))}
	for _, c := range list {
		if seen, ok := s.cfg.Registry.ClientSeen(c.ID); ok && seen.After(c.LastSeenAt) {
			c.LastSeenAt = seen
		}
		out.Clients = append(out.Clients, wire.Client{
			ID:         c.ID,
			Name:       c.Name,
			OS:         c.OS,
			Arch:       c.Arch,
			Version:    c.Version,
			CreatedAt:  c.CreatedAt,
			LastSeenAt: timePtr(c.LastSeenAt),
			Revoked:    c.Revoked(),
			Online:     !c.Revoked() && s.cfg.Registry.ClientOnline(c.ID),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) revokeClient(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := s.cfg.Accounts.RevokeClient(r.Context(), p, id); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.cfg.Registry.Disconnect(account.Principal{ClientID: id})
	w.WriteHeader(http.StatusNoContent)
}
