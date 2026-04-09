#pragma once
#include <Preferences.h>

// Keys stored in NVS namespace "config"
#define CFG_NS "config"
#define CFG_SSID "ssid"
#define CFG_PASS "pass"
#define CFG_GH_TOKEN "gh_token"
#define CFG_GH_URL "gh_url"
#define CFG_SRV_DOMAIN "srv_domain"

struct RobotConfig {
    String ssid;
    String pass;
    String ghToken;
    String ghUrl;
    String srvDomain;
};

// Load config from NVS. Returns true if all required fields are non-empty.
inline bool configLoad(RobotConfig& cfg) {
    Preferences prefs;
    prefs.begin(CFG_NS, true);
    cfg.ssid      = prefs.getString(CFG_SSID, "");
    cfg.pass      = prefs.getString(CFG_PASS, "");
    cfg.ghToken   = prefs.getString(CFG_GH_TOKEN, "");
    cfg.ghUrl     = prefs.getString(CFG_GH_URL, "");
    cfg.srvDomain = prefs.getString(CFG_SRV_DOMAIN, "");
    prefs.end();
    return cfg.ssid.length() > 0 && cfg.srvDomain.length() > 0;
}

// Save config to NVS.
inline void configSave(const RobotConfig& cfg) {
    Preferences prefs;
    prefs.begin(CFG_NS, false);
    prefs.putString(CFG_SSID, cfg.ssid);
    prefs.putString(CFG_PASS, cfg.pass);
    prefs.putString(CFG_GH_TOKEN, cfg.ghToken);
    prefs.putString(CFG_GH_URL, cfg.ghUrl);
    prefs.putString(CFG_SRV_DOMAIN, cfg.srvDomain);
    prefs.end();
}

// Global config instance populated in setup()
inline RobotConfig robotConfig;
