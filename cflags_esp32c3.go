//go:build esp32c3 || esp32c3_qemu_target

package cesp

/*
#cgo CFLAGS: -Iblobs/include/esp32c3
*/
import "C"

const wifiCPUInterrupt = 1
