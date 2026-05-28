//go:build esp32s3

package cesp

/*
#cgo CFLAGS: -Iblobs/include/esp32s3
*/
import "C"

const wifiCPUInterrupt = 12
