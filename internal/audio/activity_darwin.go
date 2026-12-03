//go:build darwin

package audio

/*
#cgo LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

static int dsh_device_has_output(AudioObjectID devID) {
	AudioObjectPropertyAddress addr = {
		kAudioDevicePropertyStreams,
		kAudioDevicePropertyScopeOutput,
		kAudioObjectPropertyElementMain
	};
	UInt32 size = 0;
	OSStatus status = AudioObjectGetPropertyDataSize(devID, &addr, 0, NULL, &size);
	return (status == noErr && size > 0) ? 1 : 0;
}

static int dsh_device_name_matches(AudioObjectID devID, const char *target) {
	AudioObjectPropertyAddress addr = {
		kAudioObjectPropertyName,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain
	};
	CFStringRef nameRef = NULL;
	UInt32 size = sizeof(CFStringRef);
	OSStatus status = AudioObjectGetPropertyData(devID, &addr, 0, NULL, &size, &nameRef);
	if (status != noErr || nameRef == NULL) {
		return 0;
	}

	char buf[512];
	Boolean ok = CFStringGetCString(nameRef, buf, sizeof(buf), kCFStringEncodingUTF8);
	CFRelease(nameRef);
	if (!ok) {
		return 0;
	}

	if (strcmp(buf, target) == 0) {
		return 1;
	}
	return strcasestr(buf, target) != NULL ? 1 : 0;
}

static AudioObjectID dsh_find_output_device(const char *target) {
	if (target == NULL || target[0] == '\0') {
		AudioObjectPropertyAddress addr = {
			kAudioHardwarePropertyDefaultOutputDevice,
			kAudioObjectPropertyScopeGlobal,
			kAudioObjectPropertyElementMain
		};
		AudioObjectID devID = kAudioObjectUnknown;
		UInt32 size = sizeof(AudioObjectID);
		if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &addr, 0, NULL, &size, &devID) != noErr) {
			return kAudioObjectUnknown;
		}
		return devID;
	}

	AudioObjectPropertyAddress addr = {
		kAudioHardwarePropertyDevices,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain
	};
	UInt32 size = 0;
	if (AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, &addr, 0, NULL, &size) != noErr || size == 0) {
		return kAudioObjectUnknown;
	}

	UInt32 count = size / sizeof(AudioObjectID);
	AudioObjectID *devices = (AudioObjectID *)malloc(size);
	if (devices == NULL) {
		return kAudioObjectUnknown;
	}

	AudioObjectID matched = kAudioObjectUnknown;
	if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &addr, 0, NULL, &size, devices) == noErr) {
		for (UInt32 i = 0; i < count; i++) {
			if (!dsh_device_has_output(devices[i])) {
				continue;
			}
			if (dsh_device_name_matches(devices[i], target)) {
				matched = devices[i];
				break;
			}
		}
	}
	free(devices);
	return matched;
}

static int dsh_is_playback_active(const char *target, OSStatus *outErr) {
	*outErr = noErr;
	AudioObjectID devID = dsh_find_output_device(target);
	if (devID == kAudioObjectUnknown) {
		return 0;
	}

	AudioObjectPropertyAddress addr = {
		kAudioDevicePropertyDeviceIsRunningSomewhere,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain
	};
	UInt32 isRunning = 0;
	UInt32 size = sizeof(UInt32);
	OSStatus status = AudioObjectGetPropertyData(devID, &addr, 0, NULL, &size, &isRunning);
	if (status != noErr) {
		*outErr = status;
		return 0;
	}
	return isRunning != 0 ? 1 : 0;
}
*/
import "C"

import (
	"fmt"
	"strings"
	"unsafe"
)

func isPlaybackActive(deviceName string) (bool, error) {
	trimmed := strings.TrimSpace(deviceName)
	var cTarget *C.char
	if trimmed != "" {
		cTarget = C.CString(trimmed)
		defer C.free(unsafe.Pointer(cTarget))
	}

	var status C.OSStatus
	active := C.dsh_is_playback_active(cTarget, &status)
	if status != 0 {
		return false, fmt.Errorf("coreaudio query failed with OSStatus %d", int(status))
	}
	return active != 0, nil
}
