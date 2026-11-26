/*
 * Hoopoo Waybar Taskbar CFFI Module
 * 
 * A Waybar CFFI module that displays Niri window icons with grouping support.
 * Limits visible icons to prevent modules-center collision.
 */

#include <gtk/gtk.h>
#include <json-glib/json-glib.h>
#include <cstdio>
#include <cstring>
#include <memory>
#include <string>
#include <vector>
#include <map>
#include <algorithm>

// CFFI interface structures (from Waybar)
extern "C" {

typedef struct wbcffi_module wbcffi_module;

typedef struct {
  wbcffi_module* obj;
  const char* waybar_version;
  GtkContainer* (*get_root_widget)(wbcffi_module*);
  void (*queue_update)(wbcffi_module*);
} wbcffi_init_info;

struct wbcffi_config_entry {
  const char* key;
  const char* value;
};

// Module instance data
struct TaskbarInstance {
  const wbcffi_init_info* init_info;
  GtkBox* container;
  std::map<std::string, GtkWidget*> button_widgets;  // app_id -> button widget
  std::map<std::string, GtkLabel*> count_labels;     // app_id -> count label
  std::map<std::string, std::string> icon_cache;     // app_id -> icon_name (cache icons)
  int max_icons;
  int icon_size;
  bool group_windows;
  bool active_first;   // Show active/focused window first
  bool active_last;    // Show active/focused window last
  GtkOrientation orientation;
  guint timeout_id;  // For periodic updates (fallback)
  GIOChannel* event_channel;  // Niri event stream
  guint event_watch_id;
  FILE* event_stream;
};

// CFFI ABI version
size_t wbcffi_version = 2;

// Forward declarations
void wbcffi_update(void* instance_ptr);
static gboolean on_timeout(gpointer data);
static void start_event_stream(TaskbarInstance* instance);

// Initialize module
void* wbcffi_init(const wbcffi_init_info* init_info,
                  const wbcffi_config_entry* config_entries,
                  size_t config_entries_len) {
  fprintf(stderr, "[HOOPOO TASKBAR] wbcffi_init called\n");
  
  auto* instance = new TaskbarInstance();
  instance->init_info = init_info;
  instance->max_icons = 0;  // Default: no limit (0 means unlimited)
  instance->icon_size = 24;  // Default
  instance->group_windows = true;  // Default
  instance->active_first = false;  // Default
  instance->active_last = false;   // Default
  instance->orientation = GTK_ORIENTATION_HORIZONTAL;  // Default
  instance->timeout_id = 0;
  instance->event_channel = nullptr;
  instance->event_watch_id = 0;
  instance->event_stream = nullptr;

  // Parse config and detect orientation from Waybar's bar position
  std::string position = "";  // Will be set from Waybar bar config
  for (size_t i = 0; i < config_entries_len; i++) {
    const char* key = config_entries[i].key;
    const char* value = config_entries[i].value;

    fprintf(stderr, "[HOOPOO TASKBAR] Config: %s = %s\n", key, value);

    if (strcmp(key, "max-icons") == 0) {
      instance->max_icons = atoi(value);
    } else if (strcmp(key, "icon-size") == 0) {
      instance->icon_size = atoi(value);
    } else if (strcmp(key, "group-windows") == 0) {
      // Parse boolean - handle both "true" and true (without quotes)
      std::string val = value;
      val.erase(std::remove(val.begin(), val.end(), '"'), val.end());
      val.erase(std::remove(val.begin(), val.end(), ' '), val.end());
      val.erase(std::remove(val.begin(), val.end(), '\n'), val.end());
      instance->group_windows = (val == "true");
      fprintf(stderr, "[HOOPOO TASKBAR] Parsed group-windows: %s\n", instance->group_windows ? "true" : "false");
    } else if (strcmp(key, "active-first") == 0) {
      std::string val = value;
      val.erase(std::remove(val.begin(), val.end(), '"'), val.end());
      val.erase(std::remove(val.begin(), val.end(), ' '), val.end());
      val.erase(std::remove(val.begin(), val.end(), '\n'), val.end());
      instance->active_first = (val == "true");
      fprintf(stderr, "[HOOPOO TASKBAR] Parsed active-first: %s\n", instance->active_first ? "true" : "false");
    } else if (strcmp(key, "active-last") == 0) {
      std::string val = value;
      val.erase(std::remove(val.begin(), val.end(), '"'), val.end());
      val.erase(std::remove(val.begin(), val.end(), ' '), val.end());
      val.erase(std::remove(val.begin(), val.end(), '\n'), val.end());
      instance->active_last = (val == "true");
      fprintf(stderr, "[HOOPOO TASKBAR] Parsed active-last: %s\n", instance->active_last ? "true" : "false");
    }
  }

  // Get bar position from Waybar's bar config (not from module config)
  // Waybar passes this through config_entries with key "__position"
  for (size_t i = 0; i < config_entries_len; i++) {
    if (strcmp(config_entries[i].key, "__position") == 0) {
      position = config_entries[i].value;
      break;
    }
  }
  
  // If not found, try to detect from parent widget hierarchy
  if (position.empty()) {
    GtkContainer* root = init_info->get_root_widget(init_info->obj);
    GtkWidget* widget = GTK_WIDGET(root);
    
    // Walk up widget tree to find orientation
    while (widget) {
      if (GTK_IS_ORIENTABLE(widget)) {
        GtkOrientation orient = gtk_orientable_get_orientation(GTK_ORIENTABLE(widget));
        if (orient == GTK_ORIENTATION_VERTICAL) {
          position = "left"; // Assume left for vertical
        } else {
          position = "top"; // Assume top for horizontal
        }
        break;
      }
      widget = gtk_widget_get_parent(widget);
    }
    
    // Final fallback
    if (position.empty()) {
      position = "top";
    }
  }

  // Strip quotes/whitespace from position
  position.erase(std::remove(position.begin(), position.end(), '"'), position.end());
  position.erase(std::remove(position.begin(), position.end(), ' '), position.end());
  position.erase(std::remove(position.begin(), position.end(), '\n'), position.end());
  position.erase(std::remove(position.begin(), position.end(), '\r'), position.end());

  // Determine orientation based on bar position
  if (position == "left" || position == "right") {
    instance->orientation = GTK_ORIENTATION_VERTICAL;
  } else {
    instance->orientation = GTK_ORIENTATION_HORIZONTAL;
  }
  
  fprintf(stderr, "[HOOPOO TASKBAR] Bar position: %s, using orientation: %s\n",
          position.c_str(),
          instance->orientation == GTK_ORIENTATION_VERTICAL ? "VERTICAL" : "HORIZONTAL");

  // Get root widget
  GtkContainer* root = init_info->get_root_widget(init_info->obj);

  // Create container with correct orientation
  instance->container = GTK_BOX(gtk_box_new(instance->orientation, 4));
  gtk_widget_show(GTK_WIDGET(instance->container));
  
  // Add CSS class for styling
  gtk_style_context_add_class(
    gtk_widget_get_style_context(GTK_WIDGET(instance->container)),
    "taskbar-container"
  );

  // Add to Waybar
  gtk_container_add(root, GTK_WIDGET(instance->container));

  // Trigger initial update
  wbcffi_update(instance);
  
  // Start event-driven updates (or fallback to polling)
  start_event_stream(instance);
  
  fprintf(stderr, "[HOOPOO TASKBAR] Initial update called, event stream or polling started\n");

  return instance;
}

// Cleanup
void wbcffi_deinit(void* instance_ptr) {
  auto* instance = static_cast<TaskbarInstance*>(instance_ptr);
  
  // Stop event stream
  if (instance->event_watch_id > 0) {
    g_source_remove(instance->event_watch_id);
  }
  if (instance->event_channel) {
    g_io_channel_shutdown(instance->event_channel, FALSE, nullptr);
    g_io_channel_unref(instance->event_channel);
  }
  if (instance->event_stream) {
    pclose(instance->event_stream);
  }
  
  // Stop periodic updates fallback
  if (instance->timeout_id > 0) {
    g_source_remove(instance->timeout_id);
  }
  
  // Clear caches
  instance->icon_cache.clear();
  
  // Clear buttons
  for (auto& pair : instance->button_widgets) {
    gtk_widget_destroy(pair.second);
  }
  instance->button_widgets.clear();
  instance->count_labels.clear();

  delete instance;
}

// Query Niri windows - returns app_id, count, and focused app_id
static std::string get_focused_app_id() {
  FILE* fp = popen("niri msg -j windows 2>/dev/null", "r");
  if (!fp) return "";

  char buffer[65536];
  size_t size = fread(buffer, 1, sizeof(buffer) - 1, fp);
  buffer[size] = '\0';
  pclose(fp);

  // Parse JSON
  JsonParser* parser = json_parser_new();
  std::string focused_app_id;
  
  if (json_parser_load_from_data(parser, buffer, -1, nullptr)) {
    JsonNode* root = json_parser_get_root(parser);
    if (root && JSON_NODE_HOLDS_ARRAY(root)) {
      JsonArray* array = json_node_get_array(root);
      guint length = json_array_get_length(array);

      for (guint i = 0; i < length; i++) {
        JsonObject* obj = json_array_get_object_element(array, i);
        
        if (json_object_has_member(obj, "is_focused") && 
            json_object_get_boolean_member(obj, "is_focused")) {
          const char* app_id = json_object_get_string_member(obj, "app_id");
          if (app_id && strlen(app_id) > 0) {
            focused_app_id = app_id;
            break;
          }
        }
      }
    }
  }
  g_object_unref(parser);
  return focused_app_id;
}

static std::vector<std::pair<std::string, int>> get_niri_windows() {
  std::vector<std::pair<std::string, int>> windows;  // app_id, count
  std::map<std::string, int> app_counts;

  FILE* fp = popen("niri msg -j windows 2>/dev/null", "r");
  if (!fp) return windows;

  char buffer[65536];
  size_t size = fread(buffer, 1, sizeof(buffer) - 1, fp);
  buffer[size] = '\0';
  pclose(fp);

  // Parse JSON
  JsonParser* parser = json_parser_new();
  if (json_parser_load_from_data(parser, buffer, -1, nullptr)) {
    JsonNode* root = json_parser_get_root(parser);
    if (root && JSON_NODE_HOLDS_ARRAY(root)) {
      JsonArray* array = json_node_get_array(root);
      guint length = json_array_get_length(array);

      for (guint i = 0; i < length; i++) {
        JsonObject* obj = json_array_get_object_element(array, i);
        const char* app_id = json_object_get_string_member(obj, "app_id");
        
        if (app_id && strlen(app_id) > 0) {
          app_counts[app_id]++;
        }
      }
    }
  }
  g_object_unref(parser);

  // Convert to vector
  for (const auto& pair : app_counts) {
    windows.push_back({pair.first, pair.second});
  }

  return windows;
}

// Find icon for app_id (comprehensive version from Waybar)
static std::string toLowerCase(const std::string& input) {
  std::string result = input;
  for (char& c : result) c = tolower(c);
  return result;
}

static std::string find_desktop_file(const std::string& app_id) {
  if (app_id.empty()) return "";

  std::vector<std::string> data_dirs = {
    std::string(g_get_user_data_dir()),
    "/usr/local/share",
    "/usr/share"
  };

  for (const auto& data_dir : data_dirs) {
    std::string app_dir = data_dir + "/applications/";
    
    // Try exact match
    std::string desktop_file = app_dir + app_id + ".desktop";
    if (g_file_test(desktop_file.c_str(), G_FILE_TEST_EXISTS)) {
      return desktop_file;
    }
    
    // Try lowercase
    std::string lower_desktop = app_dir + toLowerCase(app_id) + ".desktop";
    if (g_file_test(lower_desktop.c_str(), G_FILE_TEST_EXISTS)) {
      return lower_desktop;
    }
    
    // Try searching for files ending with app_id.desktop
    // (catches org.codeberg.dnkl.footclient.desktop for "footclient")
    GDir* dir = g_dir_open(app_dir.c_str(), 0, nullptr);
    if (dir) {
      const char* filename;
      while ((filename = g_dir_read_name(dir))) {
        std::string full_name = filename;
        std::string suffix = app_id + ".desktop";
        std::string suffix_lower = toLowerCase(app_id) + ".desktop";
        
        if (full_name.size() >= suffix.size() &&
            (full_name.compare(full_name.size() - suffix.size(), suffix.size(), suffix) == 0 ||
             full_name.compare(full_name.size() - suffix_lower.size(), suffix_lower.size(), suffix_lower) == 0)) {
          g_dir_close(dir);
          return app_dir + full_name;
        }
      }
      g_dir_close(dir);
    }
  }
  
  return "";
}

static std::string get_icon_from_desktop_file(const std::string& desktop_file) {
  GKeyFile* key_file = g_key_file_new();
  
  if (g_key_file_load_from_file(key_file, desktop_file.c_str(), G_KEY_FILE_NONE, nullptr)) {
    gchar* icon = g_key_file_get_string(key_file, "Desktop Entry", "Icon", nullptr);
    if (icon) {
      std::string result = icon;
      g_free(icon);
      g_key_file_free(key_file);
      return result;
    }
  }
  
  g_key_file_free(key_file);
  return "";
}

static std::string find_icon_path(const std::string& app_id, TaskbarInstance* instance) {
  // Check cache first
  if (instance->icon_cache.find(app_id) != instance->icon_cache.end()) {
    return instance->icon_cache[app_id];
  }
  
  GtkIconTheme* theme = gtk_icon_theme_get_default();
  std::string icon_name;
  
  // 1. Try to find desktop file and get icon name
  std::string desktop_file = find_desktop_file(app_id);
  if (!desktop_file.empty()) {
    icon_name = get_icon_from_desktop_file(desktop_file);
    if (!icon_name.empty()) {
      // If icon name is absolute path, return it directly
      if (icon_name[0] == '/') {
        instance->icon_cache[app_id] = icon_name;
        return icon_name;
      }
      // Otherwise, it's an icon name - GTK will find it
      if (gtk_icon_theme_has_icon(theme, icon_name.c_str())) {
        instance->icon_cache[app_id] = icon_name;
        return icon_name;
      }
    }
  }
  
  // 2. Try app_id directly
  if (gtk_icon_theme_has_icon(theme, app_id.c_str())) {
    instance->icon_cache[app_id] = app_id;
    return app_id;
  }

  // 3. Try lowercase
  std::string lower_id = toLowerCase(app_id);
  if (gtk_icon_theme_has_icon(theme, lower_id.c_str())) {
    instance->icon_cache[app_id] = lower_id;
    return lower_id;
  }

  // 4. Try with -desktop suffix
  std::string desktop_id = app_id + "-desktop";
  if (gtk_icon_theme_has_icon(theme, desktop_id.c_str())) {
    instance->icon_cache[app_id] = desktop_id;
    return desktop_id;
  }
  
  // 5. Try first word before space
  size_t space_pos = app_id.find(' ');
  if (space_pos != std::string::npos) {
    std::string first_word = toLowerCase(app_id.substr(0, space_pos));
    if (gtk_icon_theme_has_icon(theme, first_word.c_str())) {
      instance->icon_cache[app_id] = first_word;
      return first_word;
    }
  }
  
  // 6. Try first word before dash
  size_t dash_pos = app_id.find('-');
  if (dash_pos != std::string::npos) {
    std::string first_word = toLowerCase(app_id.substr(0, dash_pos));
    if (gtk_icon_theme_has_icon(theme, first_word.c_str())) {
      instance->icon_cache[app_id] = first_word;
      return first_word;
    }
  }

  // Fallback: return app_id anyway and cache it
  instance->icon_cache[app_id] = app_id;
  return app_id;
}

// Event stream callback - called when Niri sends an event
static gboolean on_event_stream_data(GIOChannel* channel, GIOCondition condition, gpointer data) {
  auto* instance = static_cast<TaskbarInstance*>(data);
  
  if (condition & (G_IO_HUP | G_IO_ERR)) {
    fprintf(stderr, "[HOOPOO TASKBAR] Event stream closed, falling back to polling\n");
    // Restart polling as fallback
    if (instance->timeout_id == 0) {
      instance->timeout_id = g_timeout_add(100, on_timeout, instance);
    }
    return G_SOURCE_REMOVE;
  }
  
  if (condition & G_IO_IN) {
    gchar* line = nullptr;
    gsize length = 0;
    GError* error = nullptr;
    
    GIOStatus status = g_io_channel_read_line(channel, &line, &length, nullptr, &error);
    
    if (status == G_IO_STATUS_NORMAL && line) {
      // Parse event JSON to check if it's WindowsChanged or WorkspacesChanged
      bool should_update = (strstr(line, "WindowsChanged") != nullptr || 
                            strstr(line, "WorkspacesChanged") != nullptr ||
                            strstr(line, "WindowFocusChanged") != nullptr ||
                            strstr(line, "WindowOpenedOrChanged") != nullptr ||
                            strstr(line, "WindowClosedOrChanged") != nullptr);
      
      if (should_update) {
        fprintf(stderr, "[HOOPOO TASKBAR] Event received, updating...\n");
        wbcffi_update(instance);
      }
      g_free(line);
    }
    
    if (error) {
      fprintf(stderr, "[HOOPOO TASKBAR] Event stream read error: %s\n", error->message);
      g_error_free(error);
    }
  }
  
  return G_SOURCE_CONTINUE;
}

// Start Niri event stream
static void start_event_stream(TaskbarInstance* instance) {
  // Try to start event stream
  instance->event_stream = popen("niri msg -j event-stream 2>/dev/null", "r");
  if (!instance->event_stream) {
    fprintf(stderr, "[HOOPOO TASKBAR] Failed to start event stream, using polling fallback\n");
    instance->timeout_id = g_timeout_add(100, on_timeout, instance);
    return;
  }
  
  int fd = fileno(instance->event_stream);
  instance->event_channel = g_io_channel_unix_new(fd);
  g_io_channel_set_encoding(instance->event_channel, nullptr, nullptr);
  // Don't set buffered to FALSE when using read_line
  
  instance->event_watch_id = g_io_add_watch(
    instance->event_channel,
    (GIOCondition)(G_IO_IN | G_IO_HUP | G_IO_ERR),
    on_event_stream_data,
    instance
  );
  
  fprintf(stderr, "[HOOPOO TASKBAR] Event stream started\n");
}

// Periodic update callback (fallback)
static gboolean on_timeout(gpointer data) {
  wbcffi_update(data);
  return G_SOURCE_CONTINUE;  // Keep calling
}

// Update taskbar
void wbcffi_update(void* instance_ptr) {
  auto* instance = static_cast<TaskbarInstance*>(instance_ptr);

  // Get current windows
  auto windows = get_niri_windows();
  
  // Get focused window app_id
  std::string focused_app_id = get_focused_app_id();

  // Apply limit if max_icons > 0
  if (instance->max_icons > 0 && windows.size() > (size_t)instance->max_icons) {
    windows.resize(instance->max_icons);
  }
  
  // Sort windows based on active-first or active-last
  if (!focused_app_id.empty() && (instance->active_first || instance->active_last)) {
    auto focused_it = std::find_if(windows.begin(), windows.end(),
      [&focused_app_id](const std::pair<std::string, int>& p) {
        return p.first == focused_app_id;
      });
    
    if (focused_it != windows.end()) {
      auto focused_item = *focused_it;
      windows.erase(focused_it);
      
      if (instance->active_first) {
        windows.insert(windows.begin(), focused_item);
      } else if (instance->active_last) {
        windows.push_back(focused_item);
      }
    }
  }

  // Track which app_ids are active
  std::map<std::string, bool> active_apps;
  for (const auto& win : windows) {
    active_apps[win.first] = true;
  }

  // Remove buttons for closed apps
  std::vector<std::string> to_remove;
  for (const auto& pair : instance->button_widgets) {
    if (active_apps.find(pair.first) == active_apps.end()) {
      to_remove.push_back(pair.first);
    }
  }
  for (const auto& app_id : to_remove) {
    gtk_widget_destroy(instance->button_widgets[app_id]);
    instance->button_widgets.erase(app_id);
    instance->count_labels.erase(app_id);
  }

  // Limit to max_icons (only if max_icons > 0, otherwise unlimited)
  int icon_count = 0;
  for (const auto& win : windows) {
    if (instance->max_icons > 0 && icon_count >= instance->max_icons) break;

    const std::string& app_id = win.first;
    int count = win.second;

    // Update existing button or create new
    if (instance->button_widgets.find(app_id) != instance->button_widgets.end()) {
      // Update count label if exists
      if (instance->count_labels.find(app_id) != instance->count_labels.end()) {
        char badge[16];
        snprintf(badge, sizeof(badge), "%d", count);
        gtk_label_set_text(instance->count_labels[app_id], badge);
        
        // Show/hide label based on count AND group_windows setting
        if (instance->group_windows && count > 1) {
          gtk_widget_show(GTK_WIDGET(instance->count_labels[app_id]));
        } else {
          gtk_widget_hide(GTK_WIDGET(instance->count_labels[app_id]));
        }
      }
      
      // Update active/focused CSS class
      GtkWidget* button = instance->button_widgets[app_id];
      GtkStyleContext* style_ctx = gtk_widget_get_style_context(button);
      if (app_id == focused_app_id) {
        gtk_style_context_add_class(style_ctx, "taskbar-button-active");
      } else {
        gtk_style_context_remove_class(style_ctx, "taskbar-button-active");
      }
      
      // Reorder button to correct position if active-first or active-last is enabled
      if (instance->active_first || instance->active_last) {
        gtk_box_reorder_child(instance->container, button, icon_count);
      }
    } else {
      // Create new button
      GtkButton* button = GTK_BUTTON(gtk_button_new());
      gtk_button_set_relief(button, GTK_RELIEF_NONE);
      
      // Add CSS class
      gtk_style_context_add_class(
        gtk_widget_get_style_context(GTK_WIDGET(button)),
        "taskbar-button"
      );
      
      // Add active class if this is the focused window
      if (app_id == focused_app_id) {
        gtk_style_context_add_class(
          gtk_widget_get_style_context(GTK_WIDGET(button)),
          "taskbar-button-active"
        );
      }
      
      // Use overlay to put badge on top of icon
      GtkOverlay* overlay = GTK_OVERLAY(gtk_overlay_new());
      
      // Icon as base
      std::string icon_name = find_icon_path(app_id, instance);
      GtkImage* icon = GTK_IMAGE(gtk_image_new_from_icon_name(
          icon_name.c_str(), GTK_ICON_SIZE_LARGE_TOOLBAR));
      gtk_image_set_pixel_size(icon, instance->icon_size);
      gtk_container_add(GTK_CONTAINER(overlay), GTK_WIDGET(icon));

      // Badge label as overlay (top-left corner, no margins)
      char badge[16];
      snprintf(badge, sizeof(badge), "%d", count);
      GtkLabel* label = GTK_LABEL(gtk_label_new(badge));
      
      // Add CSS class to badge
      gtk_style_context_add_class(
        gtk_widget_get_style_context(GTK_WIDGET(label)),
        "taskbar-badge"
      );
      
      // Position badge at top-left corner with NO margins
      gtk_widget_set_halign(GTK_WIDGET(label), GTK_ALIGN_START);
      gtk_widget_set_valign(GTK_WIDGET(label), GTK_ALIGN_START);
      gtk_widget_set_margin_start(GTK_WIDGET(label), 0);
      gtk_widget_set_margin_top(GTK_WIDGET(label), 0);
      gtk_widget_set_margin_end(GTK_WIDGET(label), 0);
      gtk_widget_set_margin_bottom(GTK_WIDGET(label), 0);
      
      gtk_overlay_add_overlay(overlay, GTK_WIDGET(label));
      
      // Show/hide based on count AND group_windows setting
      // Only show badge if grouping is enabled AND count > 1
      if (instance->group_windows && count > 1) {
        gtk_widget_show(GTK_WIDGET(label));
      } else {
        gtk_widget_hide(GTK_WIDGET(label));
      }

      gtk_container_add(GTK_CONTAINER(button), GTK_WIDGET(overlay));
      gtk_widget_show_all(GTK_WIDGET(button));
      
      // If count is 1, explicitly hide the label after show_all
      if (!instance->group_windows || count == 1) {
        gtk_widget_hide(GTK_WIDGET(label));
      }

      gtk_box_pack_start(instance->container, GTK_WIDGET(button), FALSE, FALSE, 0);
      instance->button_widgets[app_id] = GTK_WIDGET(button);
      instance->count_labels[app_id] = label;
    }

    icon_count++;
  }
}

} // extern "C"
