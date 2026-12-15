//go:build cgo

package wifi

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework CoreWLAN
#include <stdlib.h>
#include <string.h>
#import <CoreWLAN/CoreWLAN.h>
#import <Foundation/Foundation.h>

static char *camsweepJSON(NSDictionary *doc) {
	NSData *data = [NSJSONSerialization dataWithJSONObject:doc options:0 error:nil];
	if (data == nil) return NULL;
	NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
	return strdup([s UTF8String]);
}

static NSString *camsweepSecurity(CWNetwork *n) {
	if ([n supportsSecurity:kCWSecurityNone]) return @"Open";
	if ([n supportsSecurity:kCWSecurityWPA3Personal]) return @"WPA3-Personal";
	if ([n supportsSecurity:kCWSecurityWPA2Personal]) return @"WPA2-Personal";
	if ([n supportsSecurity:kCWSecurityWPAPersonal]) return @"WPA-Personal";
	if ([n supportsSecurity:kCWSecurityWPA3Enterprise]) return @"WPA3-Enterprise";
	if ([n supportsSecurity:kCWSecurityWPA2Enterprise]) return @"WPA2-Enterprise";
	if ([n supportsSecurity:kCWSecurityWPAEnterprise]) return @"WPA-Enterprise";
	if ([n supportsSecurity:kCWSecurityWEP]) return @"WEP";
	return @"";
}

// The caller frees the result. This only scans; it never joins a network.
static char *camsweepScan(void) {
	@autoreleasepool {
		CWInterface *iface = [[CWWiFiClient sharedWiFiClient] interface];
		if (iface == nil) return camsweepJSON(@{@"state": @"noadapter"});
		if (![iface powerOn]) return camsweepJSON(@{@"state": @"off"});
		NSError *error = nil;
		NSSet<CWNetwork *> *found = [iface scanForNetworksWithName:nil includeHidden:YES error:&error];
		if (found == nil) {
			return camsweepJSON(@{@"error": error.localizedDescription ?: @"unknown error"});
		}
		NSMutableArray *list = [NSMutableArray array];
		for (CWNetwork *n in found) {
			[list addObject:@{
				@"ssid": n.ssid ?: @"",
				@"bssid": n.bssid ?: @"",
				@"rssi": @(n.rssiValue),
				@"channel": @(n.wlanChannel.channelNumber),
				@"band": @((NSInteger)n.wlanChannel.channelBand),
				@"security": camsweepSecurity(n),
			}];
		}
		return camsweepJSON(@{
			@"networks": list,
			@"currentSSID": iface.ssid ?: @"",
			@"currentBSSID": iface.bssid ?: @"",
		});
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"unsafe"
)

// scanOS uses CoreWLAN. The call cannot be interrupted, so cancelling returns
// without waiting for it.
// TODO(verify on macos): CI compiles this, but it has not been run on a Mac.
func scanOS(ctx context.Context) (Raw, error) {
	done := make(chan []byte, 1)
	go func() {
		p := C.camsweepScan()
		if p == nil {
			done <- nil
			return
		}
		defer C.free(unsafe.Pointer(p))
		done <- []byte(C.GoString(p))
	}()
	select {
	case <-ctx.Done():
		return Raw{}, ctx.Err()
	case b := <-done:
		if b == nil {
			return Raw{}, errors.New("CoreWLAN returned nothing readable")
		}
		return parseCoreWLAN(b)
	}
}
