#pragma once
#include <Arduino.h>

// Parses the "server" setting: [ws://|wss://|http://|https://]host[:port]
// Rules: IP address or ws:// / http:// prefix -> plain WS (default port 80);
// otherwise TLS (default port 443). Explicit :port always wins.
struct ParsedUrl {
    String host;
    uint16_t port;
    bool useTls;
};

static inline ParsedUrl parseUrl(const String& domain) {
    String s = domain;
    s.trim();
    bool forceNoTls = false;
    bool forceTls = false;

    int schemeEnd = s.indexOf("://");
    if (schemeEnd >= 0) {
        forceNoTls = s.startsWith("http://") || s.startsWith("ws://");
        forceTls = s.startsWith("https://") || s.startsWith("wss://");
        s = s.substring(schemeEnd + 3);
    }
    int slash = s.indexOf('/');
    if (slash >= 0) s = s.substring(0, slash);

    String host = s;
    uint16_t port = 0;
    int colonIdx = s.indexOf(':');
    if (colonIdx > 0) {
        host = s.substring(0, colonIdx);
        port = (uint16_t)s.substring(colonIdx + 1).toInt();
    }

    bool isIp = host.charAt(0) >= '0' && host.charAt(0) <= '9';
    bool useTls = forceTls || (!forceNoTls && !isIp);
    if (port == 0) port = useTls ? 443 : 80;

    return {host, port, useTls};
}
