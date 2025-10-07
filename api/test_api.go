package api

import (
	"strings"
	"testing"

	"azure.com/novek/nu_device_manager/api/proxy"
)

func TestParseNetEvent(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"+CPSI: GSM,Online,639-02,0x101d,5202,18 EGSM 900,-77,0,26-22", "GSM"},
		{"+CPSI: GSM,Online,639-02,0x101d,5206,666 DCS 1800,-79,0,20-32", "GSM"},
		{"+CPSI: GSM,Online,639-02,0x101d,5202,18 EGSM 900,-70,0,33-29", "GSM"},
		{"+CPSI: WCDMA,Online,639-02,0x1196,65567011,WCDMA IMT 2000,106,10587,0,3.5,74,26,40,-21", "WCDMA"},
		{"+CPSI: WCDMA,Online,639-02,0x1196,65587011,WCDMA 900,106,2949,0,4.0,62,23,43,-21", "WCDMA"},
		{"+CPSI: WCDMA,Online,639-02,0x1196,65587011,WCDMA 900,106,2949,0,6.0,61,26,51,-21", "WCDMA"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if strings.HasPrefix(test.in, "+CPSI: GSM") {
				var deviceScan proxy.Device2G
				deviceScan.Parse2GNetEvent(test.in)
				if deviceScan.SystemMode != test.want {
					t.Errorf("got %s, want %s", deviceScan.SystemMode, test.want)
				}
			} else if strings.HasPrefix(test.in, "+CPSI: WCDMA") {
				var deviceScan proxy.Device3G
				deviceScan.Parse3GNetEvent(test.in)
				if deviceScan.SystemMode != test.want {
					t.Errorf("got %s, want %s", deviceScan.SystemMode, test.want)
				}
			}
		})
	}
}
