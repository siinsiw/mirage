package core

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The installer derives the same UUIDs in Python - uuid.uuid5(NAMESPACE_URL,
// exportSeed + "<id>:<k>") - and these are its answers. A link whose UUID
// differs from the server's is a link that is refused, with nothing on the
// device to say why.
func TestSlotUUIDMatchesTheInstaller(t *testing.T) {
	for k, want := range map[int]string{
		0: "5e4d9bc1-037d-5cbf-898f-07a9277c12b6",
		1: "8facc91b-c776-5882-b569-860b4b664290",
		8: "c973411e-277a-5548-b54c-f06fa771b06a",
	} {
		if got := SlotUUID("abcDEF123", k); got != want {
			t.Errorf("SlotUUID(%d) = %s, want %s", k, got, want)
		}
	}
}

func TestExportLinksByName(t *testing.T) {
	links, err := ExportLinks(ExportServer{Host: "mirage.example.com", Edge: "104.16.1.2", ID: "abcDEF123",
		SS: &MirageKeySS{Method: "chacha20-ietf-poly1305", Password: "p", Port: 8388, ExitPort: 8389}},
		[]ExportSlot{{0, "Mirage · server"}, {1, "Mirage · Germany"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("%d links", len(links))
	}

	u, err := url.Parse(links[1].VLESS)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Scheme != "vless" || u.User.Username() != SlotUUID("abcDEF123", 1) ||
		u.Host != "104.16.1.2:443" || q.Get("sni") != "mirage.example.com" ||
		q.Get("host") != "mirage.example.com" || q.Get("type") != "ws" ||
		q.Get("path") != "/vl" || q.Get("security") != "tls" || q.Get("allowInsecure") != "" {
		t.Errorf("vless link: %s", links[1].VLESS)
	}
	if u.Fragment != "Mirage · Germany" {
		t.Errorf("name: %q", u.Fragment)
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(links[1].VMess, "vmess://"))
	if err != nil {
		t.Fatal(err)
	}
	var vm map[string]string
	if err := json.Unmarshal(raw, &vm); err != nil {
		t.Fatal(err)
	}
	if vm["port"] != "443" || vm["id"] != SlotUUID("abcDEF123", 1) || vm["add"] != "104.16.1.2" || vm["host"] != "mirage.example.com" ||
		vm["path"] != "/vm" || vm["net"] != "ws" || vm["tls"] != "tls" || vm["v"] != "2" || vm["ps"] != "Mirage · Germany" {
		t.Errorf("vmess: %v", vm)
	}

	// Shadowsocks only for the server itself: its other port follows
	// whatever this app last connected to.
	if links[0].SS == "" || links[1].SS != "" {
		t.Errorf("ss links: %q %q", links[0].SS, links[1].SS)
	}
	if !strings.HasPrefix(links[0].SS, "ss://") || !strings.Contains(links[0].SS, "@mirage.example.com:8388#") {
		t.Errorf("ss link: %s", links[0].SS)
	}

	sub, _ := base64.StdEncoding.DecodeString(Subscription(links, false))
	if strings.Count(string(sub), "vless://") != 2 {
		t.Errorf("subscription: %s", sub)
	}
}

func TestExportLinksByAddress(t *testing.T) {
	links, err := ExportLinks(ExportServer{Host: "203.0.113.7", Edge: "104.16.1.2", ID: "x1"},
		[]ExportSlot{{2, "Mirage · France"}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(links[0].VLESS)
	// No Cloudflare in front of an address, and no name to vouch for: the
	// address itself, and its own certificate accepted.
	if u.Host != "203.0.113.7:443" || u.Query().Get("allowInsecure") != "1" || u.Query().Get("sni") != "" {
		t.Errorf("vless by address: %s", links[0].VLESS)
	}
}

func TestExportLinksByAddressWithARealCertificate(t *testing.T) {
	links, err := ExportLinks(ExportServer{Host: "203.0.113.7", ID: "x1", TrustedPort: 8443},
		[]ExportSlot{{2, "Mirage · France"}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(links[0].VLESS)
	// The certificate is checked by the device itself: the trusted port,
	// and nothing asking it to skip the check.
	if u.Host != "203.0.113.7:8443" || u.Query().Has("allowInsecure") || u.Query().Get("security") != "tls" {
		t.Errorf("vless with a real certificate: %s", links[0].VLESS)
	}
	// Named, or Xray-based apps send no SNI to a bare address and refuse it.
	if u.Query().Get("sni") != "203.0.113.7" || u.Query().Get("host") != "203.0.113.7" {
		t.Errorf("vless with a real certificate names no sni: %s", links[0].VLESS)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(links[0].VMess, "vmess://"))
	var vm map[string]string
	if err := json.Unmarshal(raw, &vm); err != nil || vm["port"] != "8443" || vm["allowInsecure"] != "" ||
		vm["sni"] != "203.0.113.7" || vm["host"] != "203.0.113.7" {
		t.Errorf("vmess with a real certificate: %v %v", vm, err)
	}
	// A server by name has its own real certificate already; TrustedPort
	// is only for addresses and changes nothing here.
	named, _ := ExportLinks(ExportServer{Host: "mirage.example.com", ID: "x1", TrustedPort: 8443},
		[]ExportSlot{{1, "Mirage"}})
	if u, _ := url.Parse(named[0].VLESS); u.Port() != "443" {
		t.Errorf("a named server moved to the trusted port: %s", named[0].VLESS)
	}
}

func TestTrustedByCARemembersItsAnswer(t *testing.T) {
	// A second export soon after does not wait on the same port again.
	calls := 0
	real := caDial
	caDial = func(*net.Dialer, string, *tls.Config) (*tls.Conn, error) {
		calls++
		return nil, errors.New("refused")
	}
	const key = "198.51.100.9:8443"
	t.Cleanup(func() {
		caDial = real
		caMu.Lock()
		delete(caSeen, key)
		caMu.Unlock()
	})
	if TrustedByCA("198.51.100.9", 8443, time.Second) || TrustedByCA("198.51.100.9", 8443, time.Second) {
		t.Fatal("a refused port was taken as trusted")
	}
	if calls != 1 {
		t.Fatalf("dialled %d times, want 1", calls)
	}
	caMu.Lock()
	caSeen[key] = caAnswer{at: time.Now().Add(-caRecheck - time.Second)}
	caMu.Unlock()
	TrustedByCA("198.51.100.9", 8443, time.Second)
	if calls != 2 {
		t.Fatalf("an old answer was not checked again: %d dials", calls)
	}
}

func TestTrustedByCARefusesSelfSigned(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	p, _ := strconv.Atoi(port)
	if TrustedByCA(host, p, 2*time.Second) {
		t.Fatal("a self-signed certificate was taken as trusted")
	}
	if TrustedByCA(host, 0, time.Second) {
		t.Fatal("port 0 was taken as trusted")
	}
}

func TestExportLinksOnAnotherPort(t *testing.T) {
	for _, srv := range []ExportServer{
		{Host: "203.0.113.7", Port: 8443, ID: "x1"},
		{Host: "mirage.example.com", Port: 8443, Edge: "104.16.1.2", ID: "x1"},
	} {
		links, err := ExportLinks(srv, []ExportSlot{{1, "Mirage"}})
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(links[0].VLESS)
		want := srv.Host + ":8443"
		if srv.Edge != "" {
			want = srv.Edge + ":8443"
		}
		if u.Host != want {
			t.Errorf("vless host %q, want %q", u.Host, want)
		}
		raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(links[0].VMess, "vmess://"))
		var vm map[string]string
		if err := json.Unmarshal(raw, &vm); err != nil || vm["port"] != "8443" {
			t.Errorf("vmess port: %v %v", vm["port"], err)
		}
	}
}

func TestExportNeedsAKeyThatHasIt(t *testing.T) {
	if _, err := ExportLinks(ExportServer{Host: "mirage.example.com"}, []ExportSlot{{0, "x"}}); err == nil {
		t.Error("no export id should be refused")
	}
	if _, err := ExportLinks(ExportServer{Host: "h", ID: "i"}, []ExportSlot{{MaxExportSlots + 1, "x"}}); err == nil {
		t.Error("a slot past the most there can be should be refused")
	}
}

func TestKeyCarriesExport(t *testing.T) {
	key := func(body string) string {
		return KeyPrefix + base64.RawURLEncoding.EncodeToString([]byte(body))
	}
	k, err := ParseMirageKey(key(`{"v":1,"host":"203.0.113.7","pin":"","pw":"p","apw":"a","x":{"id":"abc_DEF-1","n":8}}`))
	if err != nil {
		t.Fatal(err)
	}
	if k.Export == nil || k.Export.ID != "abc_DEF-1" || k.Export.Slots != 8 {
		t.Errorf("export: %+v", k.Export)
	}
	for _, bad := range []string{`{"id":"","n":8}`, `{"id":"a b","n":8}`, `{"id":"a","n":0}`, `{"id":"a","n":99}`} {
		if _, err := ParseMirageKey(key(`{"v":1,"host":"203.0.113.7","pw":"p","apw":"a","x":` + bad + `}`)); err == nil {
			t.Errorf("x %s should be refused", bad)
		}
	}
	// A key from before exports is still a key.
	if k, err := ParseMirageKey(key(`{"v":1,"host":"203.0.113.7","pw":"p","apw":"a"}`)); err != nil || k.Export != nil {
		t.Errorf("old key: %+v, %v", k, err)
	}
}
