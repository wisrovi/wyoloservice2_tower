//go:build linux

package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <stdlib.h>

static Display* wtower_dpy = NULL;

static void wtower_init_x11() {
    if (!wtower_dpy) {
        wtower_dpy = XOpenDisplay(NULL);
    }
}

static void wtower_get_pointer(int* out_x, int* out_y, int* out_btn) {
    *out_x = 0;
    *out_y = 0;
    *out_btn = 0;
    wtower_init_x11();
    if (!wtower_dpy) return;
    Window root = DefaultRootWindow(wtower_dpy);
    Window ret_root, ret_child;
    int rx = 0, ry = 0, wx = 0, wy = 0;
    unsigned int mask = 0;
    if (XQueryPointer(wtower_dpy, root, &ret_root, &ret_child, &rx, &ry, &wx, &wy, &mask)) {
        *out_x = rx;
        *out_y = ry;
        *out_btn = (mask & Button1Mask) ? 1 : 0;
    }
}
*/
import "C"

// getLeftClickPos returns global screen pointer coordinates and left-button state without stealing focus.
func getLeftClickPos() (int, int, bool) {
	var cx, cy, btn C.int
	C.wtower_get_pointer(&cx, &cy, &btn)
	return int(cx), int(cy), btn != 0
}
