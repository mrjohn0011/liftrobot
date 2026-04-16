#pragma once
#include <Preferences.h>

// Keys stored in NVS namespace "config"
#define CFG_NS "config"
#define CFG_SSID "ssid"
#define CFG_PASS "pass"
#define CFG_GH_TOKEN "gh_token"
#define CFG_GH_URL "gh_url"
#define CFG_SRV_DOMAIN "srv_domain"
#define CFG_FRAME_SIZE "frame_size"      // 0 = QVGA (320x240), 1 = VGA (640x480)
#define CFG_FB_COUNT "fb_count"          // 1 or 2
#define CFG_JPEG_QUALITY "jpeg_qual"     // 0-63, lower = better
#define CFG_FRAME_INTERVAL "frame_intv"  // ms between frames, e.g. 200 = 5 FPS

struct RobotConfig {
    String ssid;
    String pass;
    String ghToken;
    String ghUrl;
    String srvDomain;
    uint8_t frameSize;      // 0 = QVGA, 1 = VGA
    uint8_t fbCount;        // 1 = single, 2 = double buffering
    uint8_t jpegQuality;    // 0-63, lower = better quality
    uint16_t frameInterval; // ms between frames
};

// Load config from NVS. Returns true if all required fields are non-empty.
inline bool configLoad(RobotConfig& cfg) {
    Preferences prefs;
    prefs.begin(CFG_NS, true);
    cfg.ssid        = prefs.getString(CFG_SSID, "");
    cfg.pass        = prefs.getString(CFG_PASS, "");
    cfg.ghToken     = prefs.getString(CFG_GH_TOKEN, "");
    cfg.ghUrl       = prefs.getString(CFG_GH_URL, "");
    cfg.srvDomain   = prefs.getString(CFG_SRV_DOMAIN, "");
    cfg.frameSize     = (uint8_t)prefs.getUInt(CFG_FRAME_SIZE, 1);    // default: VGA
    cfg.fbCount       = (uint8_t)prefs.getUInt(CFG_FB_COUNT, 2);      // default: 2
    cfg.jpegQuality   = (uint8_t)prefs.getUInt(CFG_JPEG_QUALITY, 12); // default: 12
    cfg.frameInterval = (uint16_t)prefs.getUInt(CFG_FRAME_INTERVAL, 200); // default: 5 FPS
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
    prefs.putUInt(CFG_FRAME_SIZE, cfg.frameSize);
    prefs.putUInt(CFG_FB_COUNT, cfg.fbCount);
    prefs.putUInt(CFG_JPEG_QUALITY, cfg.jpegQuality);
    prefs.putUInt(CFG_FRAME_INTERVAL, cfg.frameInterval);
    prefs.end();
}

// Global config instance populated in setup()
inline RobotConfig robotConfig;
