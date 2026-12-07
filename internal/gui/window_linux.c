// GTK 3's public C ABI. Only opaque widgets are used.
#include <stddef.h>
typedef void Gtk;
extern int gtk_init_check(int *, char ***);
extern Gtk *gtk_window_new(int), *gtk_box_new(int, int),
    *gtk_progress_bar_new(void);
extern Gtk *gtk_scrolled_window_new(Gtk *, Gtk *), *gtk_text_view_new(void),
    *gtk_text_view_get_buffer(Gtk *);
extern Gtk *gtk_button_new_with_label(const char *);
extern void gtk_window_set_title(Gtk *, const char *),
    gtk_window_set_default_size(Gtk *, int, int);
extern void gtk_container_add(Gtk *, Gtk *),
    gtk_container_set_border_width(Gtk *, unsigned);
extern void gtk_box_pack_start(Gtk *, Gtk *, int, int, unsigned),
    gtk_widget_show_all(Gtk *), gtk_widget_destroy(Gtk *);
extern void gtk_widget_set_sensitive(Gtk *, int),
    gtk_text_view_set_editable(Gtk *, int),
    gtk_text_view_set_wrap_mode(Gtk *, int);
extern void gtk_text_buffer_set_text(Gtk *, const char *, int),
    gtk_progress_bar_set_fraction(Gtk *, double);
extern unsigned long g_signal_connect_data(Gtk *, const char *, void (*)(void),
                                           void *, void *, int);
extern int gtk_events_pending(void), gtk_main_iteration_do(int);
static Gtk *window, *bar, *buffer, *close_button;
static int alive = 1, complete = 0;
static int prevent_early_close(Gtk *w, void *event, void *data) {
  return !complete;
}
static void destroyed(Gtk *w, void *data) { alive = 0; }
static void close_clicked(Gtk *w, void *data) {
  if (complete)
    gtk_widget_destroy(window);
}
int rail_open(const char *title) {
  if (!gtk_init_check(NULL, NULL))
    return 0;
  window = gtk_window_new(0);
  gtk_window_set_title(window, title);
  gtk_window_set_default_size(window, 560, 280);
  Gtk *box = gtk_box_new(1, 12);
  gtk_container_set_border_width(box, 16);
  gtk_container_add(window, box);
  bar = gtk_progress_bar_new();
  gtk_box_pack_start(box, bar, 0, 0, 0);
  Gtk *scroller = gtk_scrolled_window_new(NULL, NULL),
      *view = gtk_text_view_new();
  gtk_text_view_set_editable(view, 0);
  gtk_text_view_set_wrap_mode(view, 3);
  buffer = gtk_text_view_get_buffer(view);
  gtk_container_add(scroller, view);
  gtk_box_pack_start(box, scroller, 1, 1, 0);
  close_button = gtk_button_new_with_label("Close");
  gtk_box_pack_start(box, close_button, 0, 0, 0);
  gtk_widget_set_sensitive(close_button, 0);
  g_signal_connect_data(window, "delete-event",
                        (void (*)(void))prevent_early_close, NULL, NULL, 0);
  g_signal_connect_data(window, "destroy", (void (*)(void))destroyed, NULL,
                        NULL, 0);
  g_signal_connect_data(close_button, "clicked", (void (*)(void))close_clicked,
                        NULL, NULL, 0);
  gtk_widget_show_all(window);
  return 1;
}
void rail_update(const char *s, int p, int done) {
  gtk_text_buffer_set_text(buffer, s, -1);
  gtk_progress_bar_set_fraction(bar, p / 100.0);
  complete = done;
  gtk_widget_set_sensitive(close_button, done);
}
int rail_poll(void) {
  while (gtk_events_pending())
    gtk_main_iteration_do(0);
  return alive;
}
#include <string.h>
extern Gtk *gtk_file_chooser_dialog_new(const char *, Gtk *, int, const char *,
                                        ...);
extern int gtk_dialog_run(Gtk *);
extern char *gtk_file_chooser_get_filename(Gtk *);
extern void g_free(void *);
char *rail_pick(void) {
  Gtk *dialog = gtk_file_chooser_dialog_new(
      "Select libexec/zed-editor", window, 0, "Cancel", -6, "Select", -3, NULL);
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
