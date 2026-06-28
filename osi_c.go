//go:build esp32c3 || esp32c3_qemu_target || esp32s3

package cesp

/*
#cgo CFLAGS: -Iblobs/include
#cgo CFLAGS: -Iblobs/include/local
#cgo CFLAGS: -Iblobs/headers
#cgo CFLAGS: -DCONFIG_SOC_WIFI_NAN_SUPPORT=0
#cgo CFLAGS: -DESPRADIO_PHY_PATCH_ROMFUNCS=0
#cgo CFLAGS: -fno-short-enums

#include "espradio.h"
*/
import "C"
import (
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"
)

// Scheduler:

const schedTickerMs = 5

var wifiInitDone uint32
var isrKick chan struct{}

func kickSched() {
	select {
	case isrKick <- struct{}{}:
	default:
	}
}

func startSchedTicker() {
	isrKick = make(chan struct{}, 1)
	go func() {
		ticker := time.NewTicker(schedTickerMs * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
			case <-isrKick:
			}
			schedOnce()
			runtime.Gosched()
		}
	}()
}

func schedOnce() {
	// Mask WiFi CPU interrupt before the ISR softcall.  On Xtensa (ESP32-S3)
	// the WiFi interrupt is level-triggered at level 1.  If the MAC asserts
	// its interrupt while we're already iterating the ISR handlers below,
	// the hardware ISR preempts us and re-entrantly calls the blob's ISR
	// handler, corrupting its state and crashing.  Masking first prevents
	// this; espradio_wifi_unmask() at the end re-enables the interrupt.
	C.espradio_ints_off(C.uint32_t(1 << wifiCPUInterrupt))

	// Restore ROM pointers BEFORE any blob code runs.  The blob reads
	// pTxRx, pp_wdev_funcs etc. during ISR/queue/timer processing below.
	C.espradio_restore_rom_ptrs()

	// Poll WiFi ISR: work around missing hardware interrupt on ESP32-S3.
	// Only poll after init is complete (blob ISR not registered until then).
	if atomic.LoadUint32(&wifiInitDone) != 0 {
		C.espradio_call_wifi_isr()
	}

	for C.espradio_isr_ring_tail() != C.espradio_isr_ring_head() {
		idx := C.espradio_isr_ring_tail()
		q := C.espradio_isr_ring_entry_queue(idx)
		itemPtr := C.espradio_isr_ring_entry_item(idx)
		C.espradio_queue_send(q, itemPtr, 0)
		C.espradio_isr_ring_advance_tail()
	}

	for i := 0; i < 4; i++ {
		C.espradio_event_loop_run_once()
	}
	for i := 0; i < 4; i++ {
		if C.espradio_timer_poll_due(8) == 0 {
			break
		}
	}
	for i := 0; i < 4; i++ {
		if C.espradio_esp_timer_poll_due(8) == 0 {
			break
		}
	}

	// Restore critical ROM pointer variables that WiFi DMA may have
	// corrupted (pTxRx, our_tx_eb, our_wait_eb, lmacConfMib_ptr).
	C.espradio_restore_rom_ptrs()

	C.espradio_wifi_unmask()
}

// Other OSI types.

//export espradio_on_wifi_event
func espradio_on_wifi_event(eventID WifiEventID, data unsafe.Pointer) {
	cb := eventCallback
	if cb == nil {
		return
	}
	var event WifiEvent
	event.ID = eventID
	switch eventID {
	case WifiEventID(C.WIFI_EVENT_STA_CONNECTED):
		C.espradio_netif_set_connected(1)
		ev := (*C.wifi_event_sta_connected_t)(data)
		ssidLen := int(ev.ssid_len)
		if ssidLen > 32 {
			ssidLen = 32
		}
		event.SSID = C.GoBytes(unsafe.Pointer(&ev.ssid[0]), C.int(ssidLen))
		event.Channel = uint8(ev.channel)

	case WifiEventID(C.WIFI_EVENT_STA_DISCONNECTED):
		C.espradio_netif_set_connected(0)

	case WifiEventID(C.WIFI_EVENT_STA_START):
	}
	cb(event)
}
