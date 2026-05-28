package cesp

import "strconv"

// LogLevel controls the verbosity of the WiFi blob's internal logging.
type LogLevel uint32

// Error is a cesp error code from the ESP-IDF stack.
type Error int32

func (e Error) Error() string {
	return "cesp: error " + strconv.Itoa(int(e))
}

// WifiMode is the operating mode of the WiFi driver.
type WifiMode uint32

const (
	WifiModeNone WifiMode = wifiModeNone
	WifiModeSTA  WifiMode = wifiModeSTA
	WifiModeAP   WifiMode = wifiModeAP
)

// WifiEvent carries parsed data from the blob's WiFi event callback.
type WifiEvent struct {
	ID      WifiEventID
	SSID    []byte
	Channel uint8
	Reason  uint8
}

type WifiEventID int32

const (
	WifiEventSTAConnected    WifiEventID = wifiEventSTAConnected
	WifiEventSTADisconnected WifiEventID = wifiEventSTADisconnected
	WifiEventSTAStart        WifiEventID = wifiEventSTAStart
)

// APRecord is a single result from a WiFi scan.
type APRecord struct {
	SSID string
	RSSI int8
}

var eventCallback func(event WifiEvent)

func SetWifiEventCallback(cb func(event WifiEvent)) {
	eventCallback = cb
}

// WifiInit initializes the WiFi driver and blob library.
func WifiInit() error { return wifiInit() }

// WifiInitCompleted signals to the blob that init is complete.
func WifiInitCompleted() { wifiInitCompleted() }

// WifiEspStart starts the WiFi driver (posts START to ppTask).
func WifiEspStart() error { return wifiEspStart() }

// WifiSetBlobLogLevel sets the WiFi blob's internal log level.
func WifiSetBlobLogLevel(level LogLevel) { wifiSetBlobLogLevel(level) }

// WifiSetPS enables (false) or disables (true) power-save mode.
func WifiSetPS(disablePS bool) { wifiSetPS(disablePS) }

// WifiGetMode returns the current WiFi operating mode.
func WifiGetMode() (WifiMode, error) { return wifiGetMode() }

// WifiSetMode sets the WiFi operating mode.
func WifiSetMode(mode WifiMode) error { return wifiSetMode(mode) }

// WifiSetCountryEU configures the EU regulatory domain.
func WifiSetCountryEU() error { return wifiSetCountryEU() }

// WifiEnsureOSIPtr ensures the OSI adapter pointer is valid.
func WifiEnsureOSIPtr() { wifiEnsureOSIPtr() }

// WifiRestoreROMPtrs restores critical ROM pointer variables.
func WifiRestoreROMPtrs() { wifiRestoreROMPtrs() }

// WifiSaveROMPtrs snapshots critical ROM pointer variables.
func WifiSaveROMPtrs() { wifiSaveROMPtrs() }

// HalInitClocksGo initializes hardware clocks via the chip-specific shim.
func HalInitClocksGo() { halInitClocksGo() }

// WifiSetSTAConfig sets SSID and password for station mode.
func WifiSetSTAConfig(ssid, password string) error { return wifiSetSTAConfig(ssid, password) }

// WifiConnect initiates association with the configured AP.
func WifiConnect() error { return wifiConnect() }

// WifiScan performs an active scan and returns discovered access points.
func WifiScan() ([]APRecord, error) { return wifiScan() }

// WifiSetAPConfig configures soft-AP mode parameters.
func WifiSetAPConfig(ssid, password string, channel uint8, authOpen bool) error {
	return wifiSetAPConfig(ssid, password, channel, authOpen)
}

// SniffBegin starts passive packet capture on the given channel.
func SniffBegin(channel uint8) error { return sniffBegin(channel) }

// SniffCount returns the number of packets captured since SniffBegin.
func SniffCount() uint32 { return sniffCount() }

// SniffEnd stops packet capture.
func SniffEnd() error { return sniffEnd() }

// ScanGetApRecords fetches the AP records from the last completed scan.
// Must be called after esp_wifi_scan_start completes.
func ScanGetApRecords() ([]APRecord, error) { return scanGetApRecords() }
