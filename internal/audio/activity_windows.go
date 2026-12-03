//go:build windows

package audio

/*
#cgo LDFLAGS: -lole32
#ifndef COBJMACROS
#define COBJMACROS
#endif
#include <windows.h>
#include <mmdeviceapi.h>
#include <objbase.h>
#include <wchar.h>

typedef struct DSH_IAudioMeterInformation DSH_IAudioMeterInformation;

typedef struct DSH_IAudioMeterInformationVtbl {
	HRESULT (STDMETHODCALLTYPE *QueryInterface)(DSH_IAudioMeterInformation *This, REFIID riid, void **ppvObject);
	ULONG   (STDMETHODCALLTYPE *AddRef)(DSH_IAudioMeterInformation *This);
	ULONG   (STDMETHODCALLTYPE *Release)(DSH_IAudioMeterInformation *This);
	HRESULT (STDMETHODCALLTYPE *GetPeakValue)(DSH_IAudioMeterInformation *This, float *pfPeak);
} DSH_IAudioMeterInformationVtbl;

struct DSH_IAudioMeterInformation {
	const DSH_IAudioMeterInformationVtbl *lpVtbl;
};

static const GUID DSH_CLSID_MMDeviceEnumerator = {
	0xBCDE0395, 0xE52F, 0x467C, {0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}
};
static const GUID DSH_IID_IMMDeviceEnumerator = {
	0xA95664D2, 0x9614, 0x4F35, {0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}
};
static const GUID DSH_IID_IAudioMeterInformation = {
	0xC02216F6, 0x8C67, 0x4B5B, {0x9D, 0x00, 0xD0, 0x08, 0xE7, 0x3E, 0x00, 0x64}
};
static const PROPERTYKEY DSH_PKEY_Device_FriendlyName = {
	{0xA45C254E, 0xDF1C, 0x4EFD, {0x80, 0x20, 0x67, 0xD1, 0x46, 0xA8, 0x50, 0xE0}}, 14
};

static int dsh_wcs_contains_ci(const wchar_t *haystack, const wchar_t *needle) {
	if (!haystack || !needle || needle[0] == L'\0') {
		return 0;
	}
	size_t hlen = wcslen(haystack);
	size_t nlen = wcslen(needle);
	if (nlen > hlen) {
		return 0;
	}
	for (size_t i = 0; i <= hlen - nlen; i++) {
		if (_wcsnicmp(haystack + i, needle, nlen) == 0) {
			return 1;
		}
	}
	return 0;
}

static HRESULT dsh_find_endpoint(IMMDeviceEnumerator *enumerator, const wchar_t *target, IMMDevice **outDevice) {
	*outDevice = NULL;
	if (target == NULL || target[0] == L'\0') {
		return IMMDeviceEnumerator_GetDefaultAudioEndpoint(enumerator, eRender, eConsole, outDevice);
	}

	IMMDeviceCollection *collection = NULL;
	HRESULT hr = IMMDeviceEnumerator_EnumAudioEndpoints(enumerator, eRender, DEVICE_STATE_ACTIVE, &collection);
	if (FAILED(hr) || collection == NULL) {
		return hr;
	}

	UINT count = 0;
	hr = IMMDeviceCollection_GetCount(collection, &count);
	if (SUCCEEDED(hr)) {
		for (UINT i = 0; i < count; i++) {
			IMMDevice *dev = NULL;
			if (FAILED(IMMDeviceCollection_Item(collection, i, &dev)) || dev == NULL) {
				continue;
			}
			IPropertyStore *props = NULL;
			if (SUCCEEDED(IMMDevice_OpenPropertyStore(dev, STGM_READ, &props)) && props != NULL) {
				PROPVARIANT pv;
				PropVariantInit(&pv);
				if (SUCCEEDED(IPropertyStore_GetValue(props, &DSH_PKEY_Device_FriendlyName, &pv))) {
					if (pv.vt == VT_LPWSTR && pv.pwszVal != NULL && dsh_wcs_contains_ci(pv.pwszVal, target)) {
						*outDevice = dev;
						PropVariantClear(&pv);
						IPropertyStore_Release(props);
						break;
					}
					PropVariantClear(&pv);
				}
				IPropertyStore_Release(props);
			}
			IMMDevice_Release(dev);
		}
	}
	IMMDeviceCollection_Release(collection);
	return (*outDevice != NULL) ? S_OK : HRESULT_FROM_WIN32(ERROR_NOT_FOUND);
}

static int dsh_win_is_playback_active(const wchar_t *target, HRESULT *outHR) {
	*outHR = S_OK;
	HRESULT coHR = CoInitializeEx(NULL, COINIT_MULTITHREADED);
	int didInit = (coHR == S_OK || coHR == S_FALSE);

	IMMDeviceEnumerator *enumerator = NULL;
	HRESULT hr = CoCreateInstance(
		&DSH_CLSID_MMDeviceEnumerator,
		NULL,
		CLSCTX_ALL,
		&DSH_IID_IMMDeviceEnumerator,
		(void **)&enumerator
	);
	if (FAILED(hr) || enumerator == NULL) {
		if (didInit) {
			CoUninitialize();
		}
		*outHR = hr;
		return 0;
	}

	IMMDevice *device = NULL;
	hr = dsh_find_endpoint(enumerator, target, &device);
	if (FAILED(hr) || device == NULL) {
		IMMDeviceEnumerator_Release(enumerator);
		if (didInit) {
			CoUninitialize();
		}
		// Treat missing target device safely as inactive.
		return 0;
	}

	DSH_IAudioMeterInformation *meter = NULL;
	hr = IMMDevice_Activate(device, &DSH_IID_IAudioMeterInformation, CLSCTX_ALL, NULL, (void **)&meter);
	int active = 0;
	if (SUCCEEDED(hr) && meter != NULL) {
		float peak = 0.0f;
		hr = meter->lpVtbl->GetPeakValue(meter, &peak);
		if (SUCCEEDED(hr) && peak > 0.0001f) {
			active = 1;
		}
		meter->lpVtbl->Release(meter);
	} else {
		*outHR = hr;
	}

	IMMDevice_Release(device);
	IMMDeviceEnumerator_Release(enumerator);
	if (didInit) {
		CoUninitialize();
	}
	return active;
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
)

func isPlaybackActive(deviceName string) (bool, error) {
	trimmed := strings.TrimSpace(deviceName)
	var utf16 []uint16
	var targetPtr *C.wchar_t
	if trimmed != "" {
		var err error
		utf16, err = syscall.UTF16FromString(trimmed)
		if err == nil && len(utf16) > 0 {
			targetPtr = (*C.wchar_t)(&utf16[0])
		}
	}

	var hr C.HRESULT
	active := C.dsh_win_is_playback_active(targetPtr, &hr)
	runtime.KeepAlive(utf16)
	if hr < 0 {
		return false, fmt.Errorf("wasapi meter check failed: 0x%08x", uint32(hr))
	}
	return active != 0, nil
}
