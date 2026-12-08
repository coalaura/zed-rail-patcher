// GTK 3's public C ABI. Only opaque widgets are used.
#include <stddef.h>
#include <string.h>

typedef void Gtk;

extern int gtk_init_check(int *, char ***);
extern Gtk *gtk_window_new(int);
extern Gtk *gtk_box_new(int, int);
extern Gtk *gtk_progress_bar_new(void);
extern Gtk *gtk_scrolled_window_new(Gtk *, Gtk *);
extern Gtk *gtk_text_view_new(void);
extern Gtk *gtk_text_view_get_buffer(Gtk *);
extern void gtk_window_set_title(Gtk *, const char *);
extern void gtk_window_set_default_size(Gtk *, int, int);
extern void gtk_container_add(Gtk *, Gtk *);
extern void gtk_container_set_border_width(Gtk *, unsigned);
extern void gtk_box_pack_start(Gtk *, Gtk *, int, int, unsigned);
extern void gtk_widget_show_all(Gtk *);
extern void gtk_widget_destroy(Gtk *);
extern void gtk_widget_set_sensitive(Gtk *, int);
extern void gtk_text_view_set_editable(Gtk *, int);
extern void gtk_text_view_set_wrap_mode(Gtk *, int);
extern void gtk_text_buffer_set_text(Gtk *, const char *, int);
extern void gtk_progress_bar_set_fraction(Gtk *, double);
extern unsigned long g_signal_connect_data(Gtk *, const char *, void (*)(void), void *, void *, int);
extern int gtk_events_pending(void);
extern int gtk_main_iteration_do(int);
extern Gtk *gtk_label_new(const char *);
extern Gtk *gtk_button_new_with_mnemonic(const char *);
extern void gtk_label_set_markup(Gtk *, const char *);
extern void gtk_label_set_text(Gtk *, const char *);
extern void gtk_label_set_xalign(Gtk *, float);
extern void gtk_widget_set_halign(Gtk *, int);
extern void gtk_text_view_set_monospace(Gtk *, int);
extern void gtk_text_view_set_left_margin(Gtk *, int);
extern void gtk_text_view_set_top_margin(Gtk *, int);
extern void gtk_scrolled_window_set_shadow_type(Gtk *, int);
extern Gtk *gtk_file_chooser_dialog_new(const char *, Gtk *, int, const char *, ...);
extern int gtk_dialog_run(Gtk *);
extern char *gtk_file_chooser_get_filename(Gtk *);
extern void g_free(void *);
extern char *g_strconcat(const char *, ...);
extern Gtk *gtk_message_dialog_new(Gtk *, int, int, int, const char *, ...);
extern void gtk_message_dialog_format_secondary_text(Gtk *, const char *, ...);
extern Gtk *gtk_dialog_add_button(Gtk *, const char *, int);
extern void gtk_dialog_set_default_response(Gtk *, int);
extern void gtk_widget_grab_focus(Gtk *);

static Gtk *window, *bar, *buffer, *close_button, *status;
static int alive = 1, complete = 0;

static int prevent_early_close(Gtk *widget, void *event, void *data) {
	return !complete;
}

static void destroyed(Gtk *widget, void *data) {
	alive = 0;
}

static void close_clicked(Gtk *widget, void *data) {
	if (complete) {
		gtk_widget_destroy(window);
	}
}

int rail_open(const char *title) {
	if (!gtk_init_check(NULL, NULL)) {
		return 0;
	}

	window = gtk_window_new(0);
	gtk_window_set_title(window, title);
	gtk_window_set_default_size(window, 560, 340);

	Gtk *box = gtk_box_new(1, 12);
	gtk_container_set_border_width(box, 20);
	gtk_container_add(window, box);

	Gtk *heading = gtk_label_new(NULL);
	gtk_label_set_markup(heading, "<span size='x-large' weight='bold'>Zed activity bar</span>");
	gtk_label_set_xalign(heading, 0);
	gtk_box_pack_start(box, heading, 0, 0, 0);

	status = gtk_label_new("Preparing");
	gtk_label_set_xalign(status, 0);
	gtk_box_pack_start(box, status, 0, 0, 0);

	bar = gtk_progress_bar_new();
	gtk_box_pack_start(box, bar, 0, 0, 0);

	Gtk *scroller = gtk_scrolled_window_new(NULL, NULL);
	Gtk *view = gtk_text_view_new();
	gtk_text_view_set_monospace(view, 1);
	gtk_text_view_set_left_margin(view, 8);
	gtk_text_view_set_top_margin(view, 8);
	gtk_scrolled_window_set_shadow_type(scroller, 1);
	gtk_text_view_set_editable(view, 0);
	gtk_text_view_set_wrap_mode(view, 3);
	buffer = gtk_text_view_get_buffer(view);
	gtk_container_add(scroller, view);
	gtk_box_pack_start(box, scroller, 1, 1, 0);

	close_button = gtk_button_new_with_mnemonic("_Close");
	gtk_widget_set_halign(close_button, 2);
	gtk_box_pack_start(box, close_button, 0, 0, 0);
	gtk_widget_set_sensitive(close_button, 0);

	g_signal_connect_data(window, "delete-event", (void (*)(void))prevent_early_close, NULL, NULL, 0);
	g_signal_connect_data(window, "destroy", (void (*)(void))destroyed, NULL, NULL, 0);
	g_signal_connect_data(close_button, "clicked", (void (*)(void))close_clicked, NULL, NULL, 0);
	gtk_widget_show_all(window);

	return 1;
}

void rail_update(const char *heading, const char *log, int percent, int done) {
	gtk_label_set_text(status, heading);
	gtk_text_buffer_set_text(buffer, log, -1);
	gtk_progress_bar_set_fraction(bar, percent / 100.0);
	complete = done;
	gtk_widget_set_sensitive(close_button, done);
}

int rail_poll(void) {
	while (gtk_events_pending()) {
		gtk_main_iteration_do(0);
	}

	return alive;
}

char *rail_pick(void) {
	Gtk *dialog = gtk_file_chooser_dialog_new("Select libexec/zed-editor", window, 0, "Cancel", -6, "Select", -3, NULL);
	char *result = NULL;

	if (gtk_dialog_run(dialog) == -3) {
		char *selected = gtk_file_chooser_get_filename(dialog);
		if (selected) {
			result = strdup(selected);
			g_free(selected);
		}
	}

	gtk_widget_destroy(dialog);
	return result;
}

// GtkDialog response IDs are negative. Only our explicit Apply response proceeds.
int rail_confirm(const char *title, const char *detail, const char *action) {
	Gtk *dialog = gtk_message_dialog_new(window, 3, 2, 0, "%s", title);
	gtk_window_set_title(dialog, title);
	gtk_message_dialog_format_secondary_text(dialog, "%s", detail);

	Gtk *cancel = gtk_dialog_add_button(dialog, "_Cancel", -6);
	char *label = g_strconcat("_", action, NULL);
	gtk_dialog_add_button(dialog, label, -10);
	g_free(label);
	gtk_dialog_set_default_response(dialog, -6);
	gtk_widget_grab_focus(cancel);

	int accepted = gtk_dialog_run(dialog) == -10;
	gtk_widget_destroy(dialog);
	return accepted;
}
