#ifdef __APPLE__

#include <Carbon/Carbon.h>
#include <stdio.h>
#include <string.h>

#include "inputmode_darwin.h"

// Without running the run loop, a long-running process keeps seeing the input source from its first call.
int imeMode(void) {
	CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0, true);

	TISInputSourceRef src = TISCopyCurrentKeyboardInputSource();
	if (src == NULL) {
		return -1;
	}
	int result = 0;
	CFStringRef mode = TISGetInputSourceProperty(src, kTISPropertyInputModeID);
	if (mode != NULL) {
		char buf[256];
		if (!CFStringGetCString(mode, buf, sizeof buf, kCFStringEncodingUTF8)) {
			CFRelease(src);
			return -1;
		}
		size_t n = strlen(buf), suffix = strlen(".Roman");
		result = !(n >= suffix && strcmp(buf + n - suffix, ".Roman") == 0);
	}
	CFRelease(src);
	return result;
}

static int selectBy(CFStringRef key, CFStringRef val) {
	const void *keys[] = { key };
	const void *vals[] = { val };
	CFDictionaryRef filter = CFDictionaryCreate(NULL, keys, vals, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFArrayRef list = TISCreateInputSourceList(filter, false);
	CFRelease(filter);
	if (list == NULL) {
		return -1;
	}
	int rc = -1;
	if (CFArrayGetCount(list) > 0) {
		TISInputSourceRef src = (TISInputSourceRef)CFArrayGetValueAtIndex(list, 0);
		rc = TISSelectInputSource(src) == noErr ? 0 : -1;
	}
	CFRelease(list);
	return rc;
}

int imeSelect(int ja) {
	if (ja) {
		return selectBy(kTISPropertyInputModeID, CFSTR("com.apple.inputmethod.Japanese"));
	}
	TISInputSourceRef src = TISCopyCurrentASCIICapableKeyboardInputSource();
	if (src == NULL) {
		return -1;
	}
	OSStatus st = TISSelectInputSource(src);
	CFRelease(src);
	return st == noErr ? 0 : -1;
}

int imeToken(char *out, size_t n) {
	CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0, true);
	TISInputSourceRef src = TISCopyCurrentKeyboardInputSource();
	if (src == NULL) {
		return -1;
	}
	const char *prefix = "mode:";
	CFStringRef s = TISGetInputSourceProperty(src, kTISPropertyInputModeID);
	if (s == NULL) {
		prefix = "id:";
		s = TISGetInputSourceProperty(src, kTISPropertyInputSourceID);
	}
	char id[256];
	int rc = -1;
	if (s != NULL && CFStringGetCString(s, id, sizeof id, kCFStringEncodingUTF8)) {
		rc = snprintf(out, n, "%s%s", prefix, id) < (int)n ? 0 : -1;
	}
	CFRelease(src);
	return rc;
}

int imeRestore(const char *token) {
	CFStringRef key;
	if (strncmp(token, "mode:", 5) == 0) {
		key = kTISPropertyInputModeID;
		token += 5;
	} else if (strncmp(token, "id:", 3) == 0) {
		key = kTISPropertyInputSourceID;
		token += 3;
	} else {
		return -1;
	}
	CFStringRef val = CFStringCreateWithCString(NULL, token, kCFStringEncodingUTF8);
	if (val == NULL) {
		return -1;
	}
	int rc = selectBy(key, val);
	CFRelease(val);
	return rc;
}

#endif
