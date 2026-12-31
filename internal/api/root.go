package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/root"
)

// rootHeader carries the proof of root beside the credential. Nothing passes it on: an agent never has it.
const rootHeader = "AetherRF-Root"

// loginRoutes are those about the logins of an owner: their devices, and root.
func (o operations) loginRoutes() map[string]map[string]route {
	return map[string]map[string]route{
		"/v1/me/device":                             {"PUT": {authority.DescribeDevice, o.describeDevice}},
		"/v1/admin/device-logins":                   {"GET": {authority.Inspect, anyone(o.deviceLogins)}},
		"/v1/admin/device-logins/{client_id}/asked": {"PUT": {authority.ManageStation, o.askDevice}},
		"/v1/admin/device-logins/{client_id}/trust": {"PUT": {authority.Administer, o.trustDevice}},
		"/v1/admin/device-logins/{client_id}/find": {
			"GET": {authority.Administer, o.phoneSearch}, "PUT": {authority.Administer, o.searchPhone}, "DELETE": {authority.Administer, o.endPhoneSearch},
		},
		"/v1/device-logins/{client_id}/requests": {"GET": {authority.AskPhone, o.phoneRequests}, "POST": {authority.AskPhone, o.askPhone}},
		"/v1/me/device/requests":                 {"GET": {authority.DescribeDevice, o.myRequests}},
		"/v1/me/device/requests/{request_id}":    {"POST": {authority.DescribeDevice, o.answerRequest}},
		"/v1/me/device/last-place":               {"PUT": {authority.DescribeDevice, o.keepLastPlace}},
		"/v1/root":                               {"GET": {authority.Unlock, o.rootState}},
		"/v1/root/challenge":                     {"POST": {authority.Unlock, o.askRoot}},
		"/v1/root/unlock":                        {"POST": {authority.Unlock, o.unlockRoot}},
		"/v1/root/lock":                          {"POST": {authority.Unlock, o.lockRoot}},
		"/v1/admin/root":                         {"GET": {authority.Inspect, anyone(o.rootDetails)}, "POST": {authority.Administer, o.turnOnRoot}, "DELETE": {authority.Administer, o.resetRoot}},
		"/v1/admin/root/setup-code":              {"POST": {authority.Administer, o.makeSetupCode}},
		"/v1/admin/root/recovery-codes":          {"POST": {authority.Administer, o.makeRecoveryCodes}},
		"/v1/admin/root/keys":                    {"POST": {authority.Administer, o.addRootKey}},
		"/v1/admin/root/keys/{key_id}":           {"DELETE": {authority.Administer, o.removeRootKey}},
		"/v1/admin/root/sessions/{session_id}":   {"DELETE": {authority.Administer, o.endRootSession}},
	}
}

// site is an address of the page, if it is one that the station is known by.
func (s *Server) site(origin string) root.Site {
	return root.SiteOf(origin, slices.Concat(s.cfg.Network.Addresses, s.cfg.Network.DirectAddresses()))
}

// lastsUntil is the wall clock's time when something ends that is measured in time that passed.
func (s *Server) lastsUntil(end time.Time) string {
	return journal.Stamp(s.source.Live().NowMS + time.Until(end).Milliseconds())
}

func (s *Server) rootState(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "at")
	if q.err != nil {
		return nil, q.err
	}
	set, at := s.source.Root(), s.site(q.values.Get("at"))
	out := object{"on": set.On(), "unlocked": p.Rooted(), "ways": []root.Way{}, "passkeys_here": at.Name != ""}
	if one, ok := set.Session(p.Root); ok {
		out["until"] = s.lastsUntil(one.Until)
	}
	if !p.Local {
		out["ways"] = set.Ways(p.ClientID, at)
	}
	return out, nil
}

func (s *Server) rootDetails(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	all, err := s.journal.Clients(r.Context())
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, c := range all {
		names[c.ID] = c.Name
	}
	set, keys, sessions := s.source.Root(), []object{}, []object{}
	for _, k := range set.Keys() {
		keys = append(keys, keyJSON(k, names[k.ClientID]))
	}
	for _, one := range set.Sessions() {
		sessions = append(sessions, object{
			"id": one.ID, "client_id": one.ClientID, "client_name": names[one.ClientID], "way": one.Way,
			"since": journal.Stamp(one.SinceMS), "until": s.lastsUntil(one.Until),
		})
	}
	return object{"on": set.On(), "keys": keys, "sessions": sessions, "codes_left": set.CodesLeft()}, nil
}

func keyJSON(k root.Key, client string) object {
	o := object{"id": k.ID, "kind": k.Kind, "name": k.Name, "client_id": k.ClientID, "client_name": client, "added_at": journal.Stamp(k.AddedMS)}
	if k.Address != "" {
		o["address"] = k.Address
	}
	return o
}

func (o operations) askRoot(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Purpose *root.Purpose `json:"purpose"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	purpose := given(f, "purpose", b.Purpose)
	f.check(purpose == root.Unlock || purpose == root.Enroll, "purpose must be unlock or enroll")
	if f.err != nil {
		return nil, f.err
	}
	q, err := o.control.AskRoot(r.Context(), p, purpose, o.site(r.Header.Get("Origin")))
	if err != nil {
		return nil, err
	}
	out := object{"challenge_id": q.ID, "sign": q.Sign, "expires_in_seconds": int(root.AnswerFor / time.Second)}
	if q.Passkey != nil {
		out["passkey"] = q.Passkey
	}
	return out, nil
}

// rootBody is a proof, or a new key with the proof that it works.
type rootBody struct {
	Way         *root.Way       `json:"way"`
	Kind        *root.Way       `json:"kind"`
	Name        *string         `json:"name"`
	Code        *string         `json:"code"`
	ChallengeID *string         `json:"challenge_id"`
	KeyID       *string         `json:"key_id"`
	PublicKey   *string         `json:"public_key"`
	Signature   *string         `json:"signature"`
	Credential  json.RawMessage `json:"credential"`
}

func (b rootBody) proof(f *fields, way root.Way) root.Proof {
	word := func(name string, v *string, most int) string {
		text := given(f, name, v)
		f.check(text != "" && len(text) <= most, "%s must be 1 to %d characters", name, most)
		return text
	}
	p := root.Proof{Way: way}
	if way == root.Code {
		p.Code = word("code", b.Code, 100)
	} else {
		p.ChallengeID = word("challenge_id", b.ChallengeID, 100)
	}
	if way == root.DeviceKey {
		p.Signature = word("signature", b.Signature, 400)
	}
	if way == root.Passkey {
		f.check(len(b.Credential) > 1 && b.Credential[0] == '{', "credential is required")
		p.Credential = b.Credential
	}
	f.check((b.Code != nil) == (way == root.Code) && (b.Signature != nil) == (way == root.DeviceKey) && (b.Credential != nil) == (way == root.Passkey) &&
		(b.ChallengeID == nil) == (way == root.Code), "give only what belongs to %s", way)
	return p
}

func (o operations) unlockRoot(r *http.Request, p authority.Principal) (any, error) {
	var b rootBody
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	way := given(f, "way", b.Way)
	f.check(way == root.Code || way == root.Passkey || way == root.DeviceKey, "way must be code, passkey or device_key")
	f.check(b.Kind == nil && b.Name == nil && b.PublicKey == nil, "kind, name and public_key are only for a new key")
	proof := b.proof(f, way)
	if way == root.DeviceKey {
		proof.KeyID = given(f, "key_id", b.KeyID)
	}
	f.check((b.KeyID != nil) == (way == root.DeviceKey), "key_id is only for a device_key")
	if f.err != nil {
		return nil, f.err
	}
	one, token, err := o.control.UnlockRoot(r.Context(), p, proof)
	if err != nil {
		return nil, err
	}
	return object{"token": token, "until": o.lastsUntil(one.Until), "expires_in_seconds": int(time.Until(one.Until).Round(time.Second) / time.Second)}, nil
}

func (o operations) lockRoot(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.LockRoot(r.Context(), p)
}

func (o operations) turnOnRoot(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.TurnOnRoot(r.Context(), p); err != nil {
		return nil, err
	}
	return o.rootDetails(r)
}

func (o operations) resetRoot(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.ResetRoot(r.Context(), p)
}

func (o operations) makeSetupCode(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Lasts *string `json:"lasts"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	lasts := given(f, "lasts", b.Lasts)
	f.check(lasts == "usual" || lasts == "day", "lasts must be usual or day")
	if f.err != nil {
		return nil, f.err
	}
	code, until, err := o.control.MakeSetupCode(r.Context(), p, lasts == "day")
	if err != nil {
		return nil, err
	}
	links, err := o.deviceLinks("root", code)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, object{"code": code, "links": links, "expires_at": journal.Stamp(until.UnixMilli())}}, nil
}

func (o operations) makeRecoveryCodes(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Replace *bool `json:"replace"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	replace := given(f, "replace", b.Replace)
	if f.err != nil {
		return nil, f.err
	}
	codes, err := o.control.MakeRecoveryCodes(r.Context(), p, replace)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, object{"codes": codes}}, nil
}

func (o operations) addRootKey(r *http.Request, p authority.Principal) (any, error) {
	var b rootBody
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	kind, name := given(f, "kind", b.Kind), f.label("name", b.Name)
	f.check(kind == root.Passkey || kind == root.DeviceKey, "kind must be passkey or device_key")
	f.check(b.Way == nil && b.KeyID == nil, "way and key_id are only for unlocking")
	proof := b.proof(f, kind)
	if kind == root.DeviceKey {
		proof.PublicKey = given(f, "public_key", b.PublicKey)
	}
	f.check((b.PublicKey != nil) == (kind == root.DeviceKey), "public_key is only for a device_key")
	proof.KeyName = name
	if f.err != nil {
		return nil, f.err
	}
	k, err := o.control.AddRootKey(r.Context(), p, proof)
	if err != nil {
		return nil, err
	}
	c, err := o.journal.Client(r.Context(), k.ClientID)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, keyJSON(k, c.Name)}, nil
}

func (o operations) removeRootKey(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.RemoveRootKey(r.Context(), p, r.PathValue("key_id"))
}

func (o operations) endRootSession(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.EndRootSession(r.Context(), p, r.PathValue("session_id"))
}
