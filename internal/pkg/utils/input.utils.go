package utils

// #cgo pkg-config: gtk+-3.0
// #include <gtk/gtk.h>
//
// static void set_input_area(GObject *widget, int x, int y, int w, int h) {
//     cairo_rectangle_int_t rect = {x, y, w, h};
//     cairo_region_t *region = cairo_region_create_rectangle(&rect);
//     gtk_widget_input_shape_combine_region(GTK_WIDGET(widget), region);
//     cairo_region_destroy(region);
// }
import "C"

import (
	"unsafe"

	"github.com/gotk3/gotk3/gtk"
)

// SetInputArea limits the part of the window that gets pointer events, the rest
// lets them through. An empty area ignores the pointer completely. gotk3 has no
// binding for this.
func SetInputArea(window *gtk.Window, x, y, width, height int) {
	C.set_input_area((*C.GObject)(unsafe.Pointer(window.GObject)), C.int(x), C.int(y), C.int(width), C.int(height))
}
