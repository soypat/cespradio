We are creating the cesp package.

We are taking inspiration from original espradio package inside of local/espradio. We start by extracting logic in radio.go that is C based. 

Simple C function calls which do not return struct or array types deserve a simple thin wrapper with minimal code i.e: espradio_set_blob_log_level.

Other class of functions have types that are readily convertible like esp_wifi_get_mode.

Functions that return arrays or structs require implementing the logic to marshal data from C/Go to Go/C i.e: esp_wifi_scan_get_ap_records. In these cases we implement the logic needed to determine array length,  and safely transfer array of data to and from C.

We do NOT implement high level functions like Connect, Start. These are orchestration functions and call out to several C functions. We write the thin wrapper only in this package.

We also have no concept of channels and Go runtime here. Notice how I've replaced the channel used in espradio_on_wifi_event in original version with a callback. We stick as close as possible to the provided C API for design. Note how we have not lost functionality: we can still use channels in the callback passed into the C SDK.

