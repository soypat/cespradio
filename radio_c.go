//go:build esp32c3 || esp32c3_qemu_target || esp32s3

package cesp

/*
#cgo CFLAGS: -fno-short-enums
#cgo CFLAGS: -Iblobs/include
#cgo CFLAGS: -Iblobs/include/local
#cgo CFLAGS: -Iblobs/headers
#cgo CFLAGS: -DCONFIG_SOC_WIFI_NAN_SUPPORT=0
#cgo CFLAGS: -DESPRADIO_PHY_PATCH_ROMFUNCS=0
#include "espradio.h"
#include <stdlib.h>
*/
import "C"
import (
	"bytes"
	"time"
	"unsafe"
)

const (
	espErrWifiBase    = int32(C.ESP_ERR_WIFI_BASE)
	espErrMemprotBase = int32(C.ESP_ERR_MEMPROT_BASE)
	espErrHwCrypto    = int32(C.ESP_ERR_HW_CRYPTO_BASE)
	espErrFlash       = int32(C.ESP_ERR_FLASH_BASE)
	espErrMesh        = int32(C.ESP_ERR_MESH_BASE)
	espErrNoMem       = int32(C.ESP_ERR_NO_MEM)
	espErrInvalidArg  = int32(C.ESP_ERR_INVALID_ARG)
	espErrTimeout     = int32(C.ESP_ERR_TIMEOUT)
)

func codeToErr(c C.esp_err_t) error {
	if c == C.ESP_OK {
		return nil
	}
	return Error(c)
}

const (
	logLevelNone    = LogLevel(C.WIFI_LOG_NONE)
	logLevelError   = LogLevel(C.WIFI_LOG_ERROR)
	logLevelWarning = LogLevel(C.WIFI_LOG_WARNING)
	logLevelInfo    = LogLevel(C.WIFI_LOG_INFO)
	logLevelDebug   = LogLevel(C.WIFI_LOG_DEBUG)
	logLevelVerbose = LogLevel(C.WIFI_LOG_VERBOSE)
)

const (
	wifiModeNone = WifiMode(C.WIFI_MODE_NULL)
	wifiModeSTA  = WifiMode(C.WIFI_MODE_STA)
	wifiModeAP   = WifiMode(C.WIFI_MODE_AP)
)

const (
	wifiEventSTAConnected    = WifiEventID(C.WIFI_EVENT_STA_CONNECTED)
	wifiEventSTADisconnected = WifiEventID(C.WIFI_EVENT_STA_DISCONNECTED)
	wifiEventSTAStart        = WifiEventID(C.WIFI_EVENT_STA_START)
)

// Struct or slice returning functions:

func scanGetApRecords() ([]APRecord, error) {
	var num C.uint16_t
	if code := C.esp_wifi_scan_get_ap_num(&num); code != C.ESP_OK {
		return nil, codeToErr(code)
	}
	if num == 0 {
		return nil, nil
	}

	recs := make([]C.wifi_ap_record_t, int(num))
	if code := C.esp_wifi_scan_get_ap_records(
		&num,
		(*C.wifi_ap_record_t)(unsafe.Pointer(&recs[0])),
	); code != C.ESP_OK {
		return nil, codeToErr(code)
	}

	aps := make([]APRecord, int(num))
	for i := 0; i < int(num); i++ {
		raw := C.GoBytes(unsafe.Pointer(&recs[i].ssid[0]), C.int(len(recs[i].ssid)))
		if idx := bytes.IndexByte(raw, 0); idx >= 0 {
			raw = raw[:idx]
		}
		aps[i] = APRecord{
			SSID: string(raw),
			RSSI: int8(recs[i].rssi),
		}
	}

	return aps, nil
}

func wifiScan() ([]APRecord, error) {
	C.espradio_ensure_osi_ptr()
	C.esp_wifi_set_ps(C.WIFI_PS_NONE)
	C.espradio_set_country_eu_manual()

	time.Sleep(250 * time.Millisecond)
	var scanCfg C.wifi_scan_config_t
	scanCfg.ssid = nil
	scanCfg.bssid = nil
	scanCfg.channel = 0
	scanCfg.show_hidden = false
	scanCfg.scan_type = C.WIFI_SCAN_TYPE_ACTIVE
	scanCfg.scan_time.active.min = 0
	scanCfg.scan_time.active.max = 300
	scanCfg.scan_time.passive = 500
	if code := C.esp_wifi_scan_start(&scanCfg, true); code != C.ESP_OK {
		return nil, codeToErr(code)
	}

	return scanGetApRecords()
}

// wifi lifecycle:

func wifiInit() error {
	return codeToErr(C.espradio_wifi_init())
}

func wifiInitCompleted() {
	C.espradio_wifi_init_completed()
}

func wifiEspStart() error {
	return codeToErr(C.espradio_esp_wifi_start())
}

func wifiSetBlobLogLevel(level LogLevel) {
	C.espradio_set_blob_log_level(C.uint32_t(level))
}

func wifiSetPS(disablePS bool) {
	if disablePS {
		C.esp_wifi_set_ps(C.WIFI_PS_NONE)
	} else {
		C.esp_wifi_set_ps(C.WIFI_PS_MIN_MODEM)
	}
}

func wifiGetMode() (WifiMode, error) {
	var mode C.wifi_mode_t
	code := C.esp_wifi_get_mode(&mode)
	return WifiMode(mode), codeToErr(code)
}

func wifiSetMode(mode WifiMode) error {
	return codeToErr(C.esp_wifi_set_mode(C.wifi_mode_t(mode)))
}

func wifiSetCountryEU() error {
	return codeToErr(C.espradio_set_country_eu_manual())
}

func wifiEnsureOSIPtr() {
	C.espradio_ensure_osi_ptr()
}

func wifiRestoreROMPtrs() {
	C.espradio_restore_rom_ptrs()
}

func wifiSaveROMPtrs() {
	C.espradio_save_rom_ptrs()
}

func halInitClocksGo() {
	C.espradio_hal_init_clocks_go()
}

// wifi station:

func wifiSetSTAConfig(ssid, password string) error {
	csssid := C.CString(ssid)
	cspwd := C.CString(password)
	code := C.espradio_sta_set_config(csssid, C.int(len(ssid)), cspwd, C.int(len(password)))
	C.free(unsafe.Pointer(csssid))
	C.free(unsafe.Pointer(cspwd))
	return codeToErr(code)
}

func wifiConnect() error {
	return codeToErr(C.esp_wifi_connect_internal())
}

func wifiSetAPConfig(ssid, password string, channel uint8, authOpen bool) error {
	cssid := C.CString(ssid)
	cspwd := C.CString(password)
	authInt := C.int(0)
	if authOpen {
		authInt = 1
	}
	code := C.espradio_ap_set_config(cssid, C.int(len(ssid)), cspwd, C.int(len(password)), C.uint8_t(channel), authInt)
	C.free(unsafe.Pointer(cssid))
	C.free(unsafe.Pointer(cspwd))
	return codeToErr(code)
}

// sniffer:

func sniffBegin(channel uint8) error {
	return codeToErr(C.espradio_sniff_begin(C.uint8_t(channel)))
}

func sniffCount() uint32 {
	return uint32(C.espradio_sniff_count())
}

func sniffEnd() error {
	return codeToErr(C.espradio_sniff_end())
}
