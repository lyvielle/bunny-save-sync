//go:build !windows

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

static void run_window(const char *url) {
	g_set_prgname("bunny-save-sync"); // Wayland app id / WM class: matches bunny-save-sync.desktop
	gtk_init(NULL, NULL);
	GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	gtk_window_set_title(GTK_WINDOW(win), "Bunny Save Sync");
	gtk_window_set_default_size(GTK_WINDOW(win), 980, 860);
	gtk_window_set_icon_name(GTK_WINDOW(win), "bunny-save-sync");
	GtkWidget *view = webkit_web_view_new();
	GdkRGBA bg = {0x14 / 255.0, 0x16 / 255.0, 0x1d / 255.0, 1}; // page background, avoids a white flash
	webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(view), &bg);
	gtk_container_add(GTK_CONTAINER(win), view);
	g_signal_connect(win, "destroy", G_CALLBACK(gtk_main_quit), NULL);
	webkit_web_view_load_uri(WEBKIT_WEB_VIEW(view), url);
	gtk_widget_show_all(win);
	gtk_main();
}
*/
import "C"
import "unsafe"

// runWindow shows the control page in a native GTK/WebKit window until it is closed.
func runWindow(url string) {
	cs := C.CString(url)
	defer C.free(unsafe.Pointer(cs))
	C.run_window(cs)
}
