package root

import (
	"encoding/json"
	"net"
	"net/url"
	"strings"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Site is an address of the station's page at which a browser can have a passkey. The zero Site is none.
type Site struct{ Name, Origin string }

// SiteOf recognizes the page's own address among those that the station is known by. Browsers have no passkey for an
// address in numbers, and only localhost may do without encryption.
func SiteOf(origin string, addresses []string) Site {
	at, err := url.Parse(origin)
	if err != nil || at.Hostname() == "" || net.ParseIP(at.Hostname()) != nil {
		return Site{}
	}
	here := Site{Name: strings.ToLower(at.Hostname()), Origin: origin}
	if at.Scheme == "http" && here.Name == "localhost" {
		return here
	}
	for _, one := range addresses {
		if known, err := url.Parse(one); err == nil && at.Scheme == "https" && known.Scheme == "https" && strings.EqualFold(known.Host, at.Host) {
			return here
		}
	}
	return Site{}
}

// person is a login as the library wants to see it.
type person struct {
	id, name string
	keys     []webauthn.Credential
}

func (p person) WebAuthnID() []byte                         { return []byte(p.id) }
func (p person) WebAuthnName() string                       { return p.name }
func (p person) WebAuthnDisplayName() string                { return p.name }
func (p person) WebAuthnCredentials() []webauthn.Credential { return p.keys }

// passkeys of a login at a site. Counters are not kept: most passkeys have none, because they are on several devices.
func (s *Set) passkeys(clientID string, at Site) (out []webauthn.Credential) {
	for _, k := range s.Keys() {
		if k.ClientID != clientID || k.Kind != Passkey || k.Address != at.Name {
			continue
		}
		var one webauthn.Credential
		if json.Unmarshal(k.Data, &one) == nil {
			out = append(out, one)
		}
	}
	return out
}

func (at Site) library() (*webauthn.WebAuthn, error) {
	return webauthn.New(&webauthn.Config{RPID: at.Name, RPDisplayName: "AetherRF", RPOrigins: []string{at.Origin}})
}

// ask makes what the browser needs for its dialog. The person has to be checked: a touch alone is not enough.
func (at Site) ask(who person, purpose Purpose) (any, *webauthn.SessionData, error) {
	lib, err := at.library()
	if err != nil {
		return nil, nil, err
	}
	if purpose == Enroll {
		asked, kept, err := lib.BeginRegistration(who,
			webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
				ResidentKey: protocol.ResidentKeyRequirementDiscouraged, UserVerification: protocol.VerificationRequired,
			}),
			webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
			webauthn.WithExclusions(webauthn.Credentials(who.keys).CredentialDescriptors()))
		if err != nil {
			return nil, nil, err
		}
		return asked.Response, kept, nil
	}
	if len(who.keys) == 0 {
		return nil, nil, nil
	}
	asked, kept, err := lib.BeginLogin(who, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, nil, err
	}
	return asked.Response, kept, nil
}

// made checks a new passkey and returns what to keep of it.
func (at Site) made(who person, kept webauthn.SessionData, credential []byte) ([]byte, error) {
	bad := authority.Invalid("the browser's answer does not belong to this challenge and address")
	answer, err := protocol.ParseCredentialCreationResponseBytes(credential)
	if err != nil {
		return nil, bad
	}
	lib, err := at.library()
	if err != nil {
		return nil, err
	}
	one, err := lib.CreateCredential(who, kept, answer)
	if err != nil {
		return nil, bad
	}
	return json.Marshal(one)
}

// used checks a signature with a passkey.
func (at Site) used(who person, kept webauthn.SessionData, credential []byte) bool {
	answer, err := protocol.ParseCredentialRequestResponseBytes(credential)
	if err != nil {
		return false
	}
	lib, err := at.library()
	if err != nil {
		return false
	}
	_, err = lib.ValidateLogin(who, kept, answer)
	return err == nil
}
