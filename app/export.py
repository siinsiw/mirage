"""Configs for other devices: an iPhone, a friend's laptop - anything with a
V2Ray client and no Mirage - reaching the user's own server, and through it a
provider location picked here.

The server keeps a handful of numbered locations ("slots"). Slot k is a
chain on its gost, loc-<k>, which this app points at the location's exit
that uploads best from the server, and a user on its sing-box, slot-<k>,
routed to that chain. Slot 0 is the server itself. A link is one slot as a
V2Ray client reads it: VLESS or VMess over WebSocket and TLS, through the
same nginx - and the same Cloudflare - the apps use.

The users' UUIDs are derived from one id in the key, the way the installer
derived them, so the key stays short. The phone makes the same links in
mobile/core/export.go; export-test.py holds the two to the same answers.
"""

import base64
import json
import socket
import ssl
import time
import urllib.parse
import uuid

import tunnel

VLESS_PATH = '/vl'
VMESS_PATH = '/vm'
MAX_SLOTS = 32
# Where the Mirage panel's enable-ip-cert.sh puts a real (Let's Encrypt)
# certificate for a server reached by address. mobile/core/export.go has the
# same.
CA_TRUSTED_PORT = 8443


# How long trusted_by_ca's answer for one host:port is kept. It changes only
# when the server's owner runs enable-ip-cert.sh, and a filtered port costs
# the whole timeout on every export otherwise.
CA_RECHECK = 600
_ca_seen = {}  # (host, port) -> (monotonic time, answer)


def trusted_by_ca(host, port, timeout=4):
    """True if host:port shows a certificate this computer's own roots
    accept for host (an address is checked against the certificate's
    addresses). Checked, never assumed: a link without allowInsecure to a
    self-signed port fails outright. Remembered for CA_RECHECK seconds."""
    if not 0 < int(port) < 65536:
        return False
    key = (host, int(port))
    now = time.monotonic()
    seen = _ca_seen.get(key)
    if seen and now - seen[0] < CA_RECHECK:
        return seen[1]
    ctx = ssl.create_default_context()
    try:
        with socket.create_connection(key, timeout=timeout) as raw:
            with ctx.wrap_socket(raw, server_hostname=host):
                answer = True
    except (OSError, ssl.SSLError, ValueError):
        answer = False
    _ca_seen[key] = (now, answer)
    return answer


def slot_uuid(export_id, k):
    # "relay-export:" is a wire value, not the app's name: the installer and
    # the phone derive the same UUIDs from it, and links already handed out
    # were made with it, so it outlived the rename.
    return str(uuid.uuid5(uuid.NAMESPACE_URL, f'relay-export:{export_id}:{k}'))


def _vless(uid, addr, host, by_ip, name, port=443, trusted=False):
    q = {'encryption': 'none', 'security': 'tls', 'type': 'ws',
         'path': VLESS_PATH}
    if by_ip and not trusted:
        # Its own certificate, which no device trusts by itself and these
        # clients cannot pin. The apps pin it; a link can only accept it.
        q['allowInsecure'] = '1'
    else:
        # A name, or an address with a real certificate for it. Spelled out
        # for an address too: Xray-based apps send no SNI for a bare IP
        # unless the link names it, and then refuse the certificate.
        q['sni'] = host
        q['host'] = host
    q['fp'] = 'chrome'
    query = urllib.parse.urlencode(sorted(q.items()))
    return (f'vless://{uid}@{addr}:{int(port)}?{query}#'
            + urllib.parse.quote(name, safe=''))


def _vmess(uid, addr, host, by_ip, name, port=443, trusted=False):
    m = {'v': '2', 'ps': name, 'add': addr, 'port': str(int(port)), 'id': uid,
         'aid': '0', 'scy': 'auto', 'net': 'ws', 'type': 'none',
         'path': VMESS_PATH, 'tls': 'tls', 'fp': 'chrome'}
    if by_ip and not trusted:
        m['allowInsecure'] = '1'
    else:  # as in _vless
        m['host'] = host
        m['sni'] = host
    raw = json.dumps(m, ensure_ascii=False, separators=(',', ':'),
                     sort_keys=True).encode()
    return 'vmess://' + base64.b64encode(raw).decode()


def _ss(host, ss, name):
    user = base64.urlsafe_b64encode(
        f'{ss["method"]}:{ss["password"]}'.encode()).decode().rstrip('=')
    return f'ss://{user}@{host}:{ss["port"]}#' + urllib.parse.quote(name, safe='')


def links(host, export_id, slots, edge=None, ss=None, port=443,
          trusted_port=None):
    """Every slot's links: [{k, name, vless, vmess, ss?}].

    host  the server as the key has it; edge a Cloudflare address measured
    to carry its name from here, used as the address for a server by name so
    the device does not have to look the name up on a line that lies about
    it. ss is the key's Shadowsocks, for the server's own slot only - its
    other port follows whatever this app last connected to. port is where
    the server's TLS answers, from the key - 443 unless it said otherwise.
    trusted_port, for a server by address, is a port trusted_by_ca() found
    a real certificate on: the links go there, without allowInsecure.
    """
    if not host or not export_id:
        raise ValueError("this server's key has no exported locations - run "
                         'the installer from this version again and paste '
                         'its new key')
    by_ip = tunnel.is_address(host)
    trusted = bool(by_ip and trusted_port and 0 < int(trusted_port) < 65536)
    if trusted:
        port = int(trusted_port)
    addr = edge if (edge and not by_ip and tunnel.is_address(edge)) else host
    out = []
    for slot in slots:
        k, name = int(slot['k']), str(slot['name'])
        if not 0 <= k <= MAX_SLOTS:
            raise ValueError(f'slot {k} is out of range')
        uid = slot_uuid(export_id, k)
        row = {'k': k, 'name': name,
               'vless': _vless(uid, addr, host, by_ip, name, port, trusted),
               'vmess': _vmess(uid, addr, host, by_ip, name, port, trusted)}
        if k == 0 and ss:
            row['ss'] = _ss(host, ss, name)
        out.append(row)
    return out


def subscription(rows, kind='vless'):
    """Every link of one kind, a line each, base64'd: what a client asks a
    subscription URL for, and what most of them also take pasted."""
    lines = [r[kind] for r in rows if r.get(kind)]
    return base64.b64encode('\n'.join(lines).encode()).decode()
