#include <gtk/gtk.h>
#include <string.h>

char *rail_pick(void) {
	if (!gtk_init_check(NULL, NULL)) {
		return NULL;
	}

	GtkWidget *dialog = gtk_file_chooser_dialog_new("Select libexec/zed-editor", NULL, GTK_FILE_CHOOSER_ACTION_OPEN, "_Cancel", GTK_RESPONSE_CANCEL, "_Select", GTK_RESPONSE_ACCEPT, NULL);
	char *result = NULL;

	if (gtk_dialog_run(GTK_DIALOG(dialog)) == GTK_RESPONSE_ACCEPT) {
		char *path = gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dialog));
		if (path) {
			result = strdup(path);
		}

		g_free(path);
	}

	gtk_widget_destroy(dialog);

	while (gtk_events_pending()) {
		gtk_main_iteration_do(FALSE);
	}

	return result;
}
