/*
 * Hoopoo Waybar Taskbar CFFI Module
 * 
 * A Waybar CFFI module that displays Niri window icons with grouping support.
 * Limits visible icons to prevent modules-center collision.
 */

#include <gtk/gtk.h>
#include <json-glib/json-glib.h>
#include <gio/gdesktopappinfo.h>
#include <cstdio>
#include <cstring>
#include <csignal>
#include <memory>
#include <string>
#include <vector>
#include <map>
#include <set>
#include <algorithm>

// Reorder and limit helper - handles active-first/active-last logic
template<typename T>
static void reorder_and_limit(std::vector<T>& items, T focused_item, bool has_focused,
                               bool active_first, bool active_last, int max_items) {
  if (active_first && has_focused) {
    // Move focused to front BEFORE limiting
    auto it = std::find(items.begin(), items.end(), focused_item);
    if (it != items.end()) {
      items.erase(it);
      items.insert(items.begin(), focused_item);
    }
    
    // Apply limit
    if (max_items > 0 && items.size() > (size_t)max_items) {
      items.resize(max_items);
    }
  } else if (active_last && has_focused) {
    // Apply limit FIRST, ensuring focused is included
    if (max_items > 0 && items.size() > (size_t)max_items) {
      // Remove focused temporarily
      auto it = std::find(items.begin(), items.end(), focused_item);
      if (it != items.end()) {
        items.erase(it);
      }
      // Resize to limit-1
      items.resize(max_items - 1);
      // Add focused back at end
      items.push_back(focused_item);
    }
    
    // Move focused to end (might already be there)
    auto it = std::find(items.begin(), items.end(), focused_item);
    if (it != items.end()) {
      items.erase(it);
      items.push_back(focused_item);
    }
  } else {
    // No reordering, just apply limit
    if (max_items > 0 && items.size() > (size_t)max_items) {
      items.resize(max_items);
    }
  }
}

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

// Window data structure
struct Window {
  int id;
  std::string app_id;
  std::string title;
  int pid;
  int workspace_id;
  bool is_focused;
  
  Window() : id(0), pid(0), workspace_id(0), is_focused(false) {}
  Window(int window_id, const std::string& app, const std::string& win_title, 
         int process_id, int ws_id, bool focused)
    : id(window_id), app_id(app), title(win_title), pid(process_id), 
      workspace_id(ws_id), is_focused(focused) {}
};

// Group data - one button per app_id
struct Group {
  std::string app_id;
  std::vector<int> window_ids;  // IDs of windows in this group
  GtkButton* button;
  GtkLabel* badge;
  GtkImage* icon;
  
  Group() : button(nullptr), badge(nullptr), icon(nullptr) {}
  Group(const std::string& app) : app_id(app), button(nullptr), badge(nullptr), icon(nullptr) {}
};

// Module instance data
struct TaskbarInstance {
  const wbcffi_init_info* init_info;
  GtkBox* container;
  std::map<int, Window> windows;              // window_id -> Window
  std::map<std::string, Group> groups;        // app_id -> Group (for grouped mode)
  std::map<std::string, std::string> icon_cache;  // app_id -> icon_name (cache icons)
  GtkLabel* active_title_label;  // Label for active window title
  int max_icons;
  int icon_size;
  bool group_windows;
  bool show_window_count;  // Show badge with count (requires group_windows)
  bool active_first;   // Show active/focused window first
  bool active_last;    // Show active/focused window last
  bool show_active_title;  // Show active window title next to icon (requires active-first or active-last)
  bool tooltip_enabled;
  std::string tooltip_format;
  bool click_activate;         // Click to activate window
  bool middle_click_close;     // Middle click to close window
  int signal;                  // RTMIN+n offset to filter on (-1 = any signal)
  std::set<std::string> ignore_list;  // app_ids to ignore
  bool active_only;            // Show only the active/focused window
  bool all_outputs;            // Show windows from all outputs (default: focused output only)
  GtkOrientation orientation;
};

// CFFI ABI version
size_t wbcffi_version = 2;

// Helper functions
static bool parse_bool(const char* value) {
  if (!value) return false;
  std::string val = value;
  val.erase(std::remove(val.begin(), val.end(), '"'), val.end());
  val.erase(std::remove(val.begin(), val.end(), ' '), val.end());
  val.erase(std::remove(val.begin(), val.end(), '\n'), val.end());
  return val == "true";
}

static std::string format_tooltip(const std::string& template_str, const Window& win) {
  std::string formatted = template_str;
  
  // Replace {title}
  size_t pos = formatted.find("{title}");
  if (pos != std::string::npos) {
    std::string title_text = win.title.empty() ? win.app_id : win.title;
    formatted.replace(pos, 7, title_text);
  }
  
  // Replace {app_id}
  pos = formatted.find("{app_id}");
  if (pos != std::string::npos) {
    formatted.replace(pos, 8, win.app_id);
  }
  
  // Replace {pid}
  pos = formatted.find("{pid}");
  if (pos != std::string::npos) {
    formatted.replace(pos, 5, std::to_string(win.pid));
  }
  
  // Replace {workspace_id}
  pos = formatted.find("{workspace_id}");
  if (pos != std::string::npos) {
    formatted.replace(pos, 14, std::to_string(win.workspace_id));
  }
  
  return formatted;
}

// Forward declarations (need these before load_icon_widget)
static std::string toLowerCase(const std::string& input);
static std::string find_desktop_file(const std::string& app_id);
static std::string get_icon_from_desktop_file(const std::string& desktop_file);
static std::string find_icon_path(const std::string& app_id, TaskbarInstance* instance);

static GtkImage* load_icon_widget(const std::string& app_id, TaskbarInstance* instance) {
  std::string icon_name = find_icon_path(app_id, instance);
  GtkImage* icon;
  
  if (!icon_name.empty() && icon_name[0] == '/') {
    // Absolute path - load from file with proper scaling
    int scale_factor = gtk_widget_get_scale_factor(GTK_WIDGET(instance->container));
    int scaled_size = instance->icon_size * scale_factor;
    
    GdkPixbuf* pixbuf = gdk_pixbuf_new_from_file_at_scale(
        icon_name.c_str(), scaled_size, scaled_size, TRUE, nullptr);
    if (pixbuf) {
      // Create cairo surface with proper scale factor
      cairo_surface_t* surface = gdk_cairo_surface_create_from_pixbuf(
          pixbuf, scale_factor, nullptr);
      icon = GTK_IMAGE(gtk_image_new_from_surface(surface));
      cairo_surface_destroy(surface);
      g_object_unref(pixbuf);
    } else {
      // Fallback to icon name if file load fails
      icon = GTK_IMAGE(gtk_image_new_from_icon_name(
          "application-x-executable", GTK_ICON_SIZE_LARGE_TOOLBAR));
      gtk_image_set_pixel_size(icon, instance->icon_size);
    }
  } else {
    // Icon name - use GTK icon theme
    icon = GTK_IMAGE(gtk_image_new_from_icon_name(
        icon_name.c_str(), GTK_ICON_SIZE_LARGE_TOOLBAR));
    gtk_image_set_pixel_size(icon, instance->icon_size);
  }
  
  return icon;
}

// Forward declarations
void wbcffi_update(void* instance_ptr);
static void update_grouped_mode(TaskbarInstance* instance);
static void update_ungrouped_mode(TaskbarInstance* instance);

// Initialize module
void* wbcffi_init(const wbcffi_init_info* init_info,
                  const wbcffi_config_entry* config_entries,
                  size_t config_entries_len) {
  
  auto* instance = new TaskbarInstance();
  instance->init_info = init_info;
  instance->active_title_label = nullptr;  // Will be created if needed
  instance->max_icons = 0;  // Default: no limit (0 means unlimited)
  instance->icon_size = 24;  // Default
  instance->group_windows = false;  // Default: each window separate
  instance->show_window_count = false;  // Default: no badges
  instance->active_first = false;  // Default
  instance->active_last = false;   // Default
  instance->show_active_title = false;  // Default: no active title
  instance->tooltip_enabled = false;  // Default: no tooltips
  instance->tooltip_format = "{title}";  // Default
  instance->click_activate = true;  // Default
  instance->middle_click_close = false;  // Default
  instance->signal = -1;  // Default: refresh on any RT signal (no filtering)
  instance->active_only = false;  // Default: show all windows
  instance->all_outputs = true;  // Default: show all windows from all outputs
  instance->orientation = GTK_ORIENTATION_HORIZONTAL;  // Default

  // Parse config and detect orientation from Waybar's bar position
  std::string position = "";  // Will be set from Waybar bar config
  std::string ignore_list_str = "";  // Comma-separated or JSON array
  
  for (size_t i = 0; i < config_entries_len; i++) {
    const char* key = config_entries[i].key;
    const char* value = config_entries[i].value;


    if (strcmp(key, "max-icons") == 0) {
      instance->max_icons = atoi(value);
    } else if (strcmp(key, "icon-size") == 0) {
      instance->icon_size = atoi(value);
    } else if (strcmp(key, "group-windows") == 0) {
      instance->group_windows = parse_bool(value);
    } else if (strcmp(key, "show-window-count") == 0) {
      instance->show_window_count = parse_bool(value);
    } else if (strcmp(key, "active-first") == 0) {
      instance->active_first = parse_bool(value);
    } else if (strcmp(key, "active-last") == 0) {
      instance->active_last = parse_bool(value);
    } else if (strcmp(key, "show-active-title") == 0) {
      instance->show_active_title = parse_bool(value);
    } else if (strcmp(key, "tooltip") == 0) {
      instance->tooltip_enabled = parse_bool(value);
    } else if (strcmp(key, "tooltip-format") == 0) {
      std::string val = value;
      val.erase(std::remove(val.begin(), val.end(), '"'), val.end());
      val.erase(std::remove(val.begin(), val.end(), '\n'), val.end());
      instance->tooltip_format = val;
    } else if (strcmp(key, "click-activate") == 0) {
      instance->click_activate = parse_bool(value);
    } else if (strcmp(key, "middle-click-close") == 0) {
      instance->middle_click_close = parse_bool(value);
    } else if (strcmp(key, "signal") == 0) {
      instance->signal = atoi(value);
    } else if (strcmp(key, "active-only") == 0) {
      instance->active_only = parse_bool(value);
    } else if (strcmp(key, "all-outputs") == 0) {
      instance->all_outputs = parse_bool(value);
    } else if (strcmp(key, "ignore-list") == 0) {
      ignore_list_str = value;
    } else if (strcmp(key, "orientation") == 0) {
      // User can explicitly set orientation: "vertical" or "horizontal"
      position = value;
    } else if (strcmp(key, "__position") == 0) {
      position = value;
    }
  }
  
  // Parse ignore-list (comma-separated string or JSON array)
  if (!ignore_list_str.empty()) {
    // Strip quotes, brackets, spaces, tabs, newlines
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), '"'), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), '['), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), ']'), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), ' '), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), '\t'), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), '\n'), ignore_list_str.end());
    ignore_list_str.erase(std::remove(ignore_list_str.begin(), ignore_list_str.end(), '\r'), ignore_list_str.end());
    
    // Split by comma
    size_t start = 0;
    size_t comma_pos;
    while ((comma_pos = ignore_list_str.find(',', start)) != std::string::npos) {
      std::string app_id = ignore_list_str.substr(start, comma_pos - start);
      if (!app_id.empty()) {
        instance->ignore_list.insert(app_id);
      }
      start = comma_pos + 1;
    }
    // Last item
    std::string app_id = ignore_list_str.substr(start);
    if (!app_id.empty()) {
      instance->ignore_list.insert(app_id);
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

  // Determine orientation based on bar position or explicit orientation config
  if (position == "left" || position == "right" || position == "vertical") {
    instance->orientation = GTK_ORIENTATION_VERTICAL;
  } else if (position == "top" || position == "bottom" || position == "horizontal") {
    instance->orientation = GTK_ORIENTATION_HORIZONTAL;
  } else {
    // Fallback to horizontal if unknown
    instance->orientation = GTK_ORIENTATION_HORIZONTAL;
  }

  // Validate config for conflicts
  if (instance->active_first && instance->active_last) {
    fprintf(stderr, "[HOOPOO TASKBAR] ERROR: Both active-first and active-last are enabled. Using active-first only.\n");
    instance->active_last = false;
  }
  
  if (instance->show_window_count && !instance->group_windows) {
    fprintf(stderr, "[HOOPOO TASKBAR] ERROR: show-window-count requires group-windows to be enabled. Disabling show-window-count.\n");
    instance->show_window_count = false;
  }
  
  if (instance->show_active_title && !instance->active_first && !instance->active_last) {
    fprintf(stderr, "[HOOPOO TASKBAR] ERROR: show-active-title requires active-first or active-last to be enabled. Disabling show-active-title.\n");
    instance->show_active_title = false;
  }

  // Get root widget
  GtkContainer* root = init_info->get_root_widget(init_info->obj);

  // Create container with correct orientation
  instance->container = GTK_BOX(gtk_box_new(instance->orientation, 4));
  gtk_widget_show(GTK_WIDGET(instance->container));
  
  // Set widget name for CSS styling (#taskbar)
  gtk_widget_set_name(GTK_WIDGET(instance->container), "taskbar");
  
  // Create active title label if enabled (don't pack yet, will be positioned during update)
  if (instance->show_active_title) {
    instance->active_title_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_ellipsize(instance->active_title_label, PANGO_ELLIPSIZE_END);
    gtk_widget_set_name(GTK_WIDGET(instance->active_title_label), "active-title");
    gtk_widget_set_hexpand(GTK_WIDGET(instance->active_title_label), FALSE);
    gtk_widget_set_halign(GTK_WIDGET(instance->active_title_label), GTK_ALIGN_START);
    // Don't pack yet - will be added in correct position during first update
  }

  // Add to Waybar
  gtk_container_add(root, GTK_WIDGET(instance->container));

  // Trigger initial update
  wbcffi_update(instance);
  

  return instance;
}

// Cleanup
void wbcffi_deinit(void* instance_ptr) {
  auto* instance = static_cast<TaskbarInstance*>(instance_ptr);
  
  // Clear caches
  instance->icon_cache.clear();
  
  // Clear buttons from groups
  for (auto& pair : instance->groups) {
    if (pair.second.button) {
      gtk_widget_destroy(GTK_WIDGET(pair.second.button));
    }
  }
  instance->groups.clear();
  instance->windows.clear();

  delete instance;
}

// Handle POSIX signals from Waybar
void wbcffi_refresh(void* instance_ptr, int signal) {
  auto* instance = static_cast<TaskbarInstance*>(instance_ptr);
  
  // If a signal offset is configured, ignore other modules' RT signals
  if (instance->signal >= 0 && signal != SIGRTMIN + instance->signal) {
    return;
  }
  
  wbcffi_update(instance_ptr);
}

// Query Niri windows - returns full window data
static std::vector<Window> get_niri_windows() {
  std::vector<Window> windows;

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
        
        int id = json_object_get_int_member(obj, "id");
        const char* app_id = json_object_get_string_member(obj, "app_id");
        const char* title = json_object_get_string_member(obj, "title");
        int pid = json_object_get_int_member(obj, "pid");
        int workspace_id = json_object_get_int_member(obj, "workspace_id");
        bool is_focused = json_object_has_member(obj, "is_focused") && 
                          json_object_get_boolean_member(obj, "is_focused");
        
        if (app_id && strlen(app_id) > 0) {
          windows.emplace_back(id, app_id, title ? title : "", pid, workspace_id, is_focused);
        }
      }
    }
  }
  g_object_unref(parser);

  return windows;
}

// Get workspace IDs on focused output
static std::set<int> get_focused_output_workspace_ids() {
  std::set<int> workspace_ids;
  
  FILE* fp = popen("niri msg -j workspaces 2>/dev/null", "r");
  if (!fp) return workspace_ids;
  
  char buffer[32768];
  size_t size = fread(buffer, 1, sizeof(buffer) - 1, fp);
  buffer[size] = '\0';
  pclose(fp);
  
  JsonParser* parser = json_parser_new();
  std::string focused_output;
  
  if (json_parser_load_from_data(parser, buffer, -1, nullptr)) {
    JsonNode* root = json_parser_get_root(parser);
    if (root && JSON_NODE_HOLDS_ARRAY(root)) {
      JsonArray* array = json_node_get_array(root);
      guint length = json_array_get_length(array);
      
      // Find focused workspace's output
      for (guint i = 0; i < length; i++) {
        JsonObject* obj = json_array_get_object_element(array, i);
        bool is_focused = json_object_has_member(obj, "is_focused") &&
                          json_object_get_boolean_member(obj, "is_focused");
        if (is_focused) {
          const char* output = json_object_get_string_member(obj, "output");
          if (output) {
            focused_output = output;
            break;
          }
        }
      }
      
      // Get all workspace IDs on focused output
      if (!focused_output.empty()) {
        for (guint i = 0; i < length; i++) {
          JsonObject* obj = json_array_get_object_element(array, i);
          const char* output = json_object_get_string_member(obj, "output");
          if (output && focused_output == output) {
            int ws_id = json_object_get_int_member(obj, "id");
            workspace_ids.insert(ws_id);
          }
        }
      }
    }
  }
  g_object_unref(parser);
  
  return workspace_ids;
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

  std::vector<std::string> app_folders = {
    "applications/",
    "applications/kde/",
    "applications/org.kde."
  };

  for (const auto& data_dir : data_dirs) {
    for (const auto& app_folder : app_folders) {
      std::string app_dir = data_dir + "/" + app_folder;
      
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
    }
  }
  
  // Last resort: use g_desktop_app_info_search() for fuzzy matching
  // This catches cases like org.hoopoo.disk-usage → org.omarchy.disk-usage.desktop
  if (g_utf8_validate(app_id.c_str(), app_id.size(), nullptr)) {
    gchar*** desktop_list = g_desktop_app_info_search(app_id.c_str());
    if (desktop_list && desktop_list[0] && desktop_list[0][0]) {
      std::string result;
      
      // Try to find best match
      for (size_t i = 0; desktop_list[0][i]; i++) {
        GDesktopAppInfo* app_info = g_desktop_app_info_new(desktop_list[0][i]);
        if (app_info) {
          const char* filename = g_desktop_app_info_get_filename(app_info);
          if (filename) {
            result = filename;
            g_object_unref(app_info);
            break;
          }
          g_object_unref(app_info);
        }
      }
      
      // Free the search results
      for (size_t group = 0; desktop_list[group]; group++) {
        g_strfreev(desktop_list[group]);
      }
      g_free(desktop_list);
      
      if (!result.empty()) {
        return result;
      }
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
  
  // 5. Try last part after dot (org.hoopoo.disk-usage → disk-usage)
  size_t last_dot_pos = app_id.rfind('.');
  if (last_dot_pos != std::string::npos && last_dot_pos < app_id.size() - 1) {
    std::string last_part = app_id.substr(last_dot_pos + 1);
    if (gtk_icon_theme_has_icon(theme, last_part.c_str())) {
      instance->icon_cache[app_id] = last_part;
      return last_part;
    }
    // Try lowercase version
    std::string last_part_lower = toLowerCase(last_part);
    if (gtk_icon_theme_has_icon(theme, last_part_lower.c_str())) {
      instance->icon_cache[app_id] = last_part_lower;
      return last_part_lower;
    }
  }
  
  // 6. Try first word before space
  size_t space_pos = app_id.find(' ');
  if (space_pos != std::string::npos) {
    std::string first_word = toLowerCase(app_id.substr(0, space_pos));
    if (gtk_icon_theme_has_icon(theme, first_word.c_str())) {
      instance->icon_cache[app_id] = first_word;
      return first_word;
    }
  }
  
  // 7. Try first word before dash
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


// Click handler - focus window (cycles through grouped windows)
static void on_button_clicked(GtkButton* button, gpointer user_data) {
  auto* instance = static_cast<TaskbarInstance*>(user_data);
  
  if (!instance->click_activate) return;
  
  // Get window IDs from button data
  gpointer data = g_object_get_data(G_OBJECT(button), "window_ids");
  if (!data) return;
  
  std::vector<int>* window_ids = static_cast<std::vector<int>*>(data);
  if (window_ids->empty()) return;
  
  // Get app_id from button
  gpointer app_id_data = g_object_get_data(G_OBJECT(button), "app_id");
  if (!app_id_data) {
    // Fallback: focus first window
    int window_id = (*window_ids)[0];
    char cmd[256];
    snprintf(cmd, sizeof(cmd), "niri msg action focus-window --id %d", window_id);
    system(cmd);
    return;
  }
  
  std::string clicked_app_id = *static_cast<std::string*>(app_id_data);
  
  // Find currently focused window
  int focused_window_id = -1;
  std::string focused_app_id;
  for (const auto& pair : instance->windows) {
    if (pair.second.is_focused) {
      focused_window_id = pair.first;
      focused_app_id = pair.second.app_id;
      break;
    }
  }
  
  int target_window_id = -1;
  
  if (focused_app_id == clicked_app_id && window_ids->size() > 1) {
    // Same group clicked - cycle to next window
    // Find current window position in group
    int current_index = -1;
    for (size_t i = 0; i < window_ids->size(); i++) {
      if ((*window_ids)[i] == focused_window_id) {
        current_index = i;
        break;
      }
    }
    
    if (current_index >= 0) {
      // Focus next window (wrap around to 0 if at end)
      int next_index = (current_index + 1) % window_ids->size();
      target_window_id = (*window_ids)[next_index];
    } else {
      // Current window not found in group (shouldn't happen), focus first
      target_window_id = (*window_ids)[0];
    }
  } else {
    // Different group clicked - focus first window
    target_window_id = (*window_ids)[0];
  }
  
  char cmd[256];
  snprintf(cmd, sizeof(cmd), "niri msg action focus-window --id %d", target_window_id);
  system(cmd);
}

// Middle click handler - close window
static gboolean on_button_press(GtkWidget* widget, GdkEventButton* event, gpointer user_data) {
  auto* instance = static_cast<TaskbarInstance*>(user_data);
  
  if (event->button == 2 && instance->middle_click_close) {  // Middle click
    // Get window IDs from button data
    gpointer data = g_object_get_data(G_OBJECT(widget), "window_ids");
    if (!data) return FALSE;
    
    std::vector<int>* window_ids = static_cast<std::vector<int>*>(data);
    if (window_ids->empty()) return FALSE;
    
    // Close the first window
    int window_id = (*window_ids)[0];
    
    char cmd[256];
    snprintf(cmd, sizeof(cmd), "niri msg action close-window --id %d", window_id);
    system(cmd);
    
    // Trigger immediate update (event stream also refreshes once Niri removes it)
    wbcffi_update(instance);
    
    return TRUE;  // Event handled
  }
  
  return FALSE;  // Let other handlers process
}

// Update taskbar
void wbcffi_update(void* instance_ptr) {
  auto* instance = static_cast<TaskbarInstance*>(instance_ptr);

  // Get current windows from Niri
  auto niri_windows = get_niri_windows();
  
  // Lazy-load workspace query (only when needed)
  std::set<int> focused_output_workspaces;
  bool workspace_query_done = false;
  
  // Filter windows
  std::map<int, Window> new_windows;
  for (const auto& win : niri_windows) {
    // Skip windows in ignore-list (FASTEST - O(1) set lookup)
    if (instance->ignore_list.count(win.app_id) > 0) {
      continue;
    }
    
    // Skip non-focused windows if active-only is enabled (CHEAP - O(1) bool check)
    if (instance->active_only && !win.is_focused) {
      continue;
    }
    
    // Skip windows not on focused output (EXPENSIVE - requires workspace query)
    // Only query workspaces if we have windows that passed the cheap filters
    if (!instance->all_outputs) {
      if (!workspace_query_done) {
        focused_output_workspaces = get_focused_output_workspace_ids();
        workspace_query_done = true;
      }
      
      if (!focused_output_workspaces.empty()) {
        if (focused_output_workspaces.count(win.workspace_id) == 0) {
          continue;
        }
      }
    }
    
    new_windows[win.id] = win;
  }
  instance->windows = new_windows;
  
  if (instance->group_windows) {
    // GROUPED MODE: Group windows by app_id
    update_grouped_mode(instance);
  } else {
    // UNGROUPED MODE: Each window gets its own button
    update_ungrouped_mode(instance);
  }
  
  // Update active title label AFTER icons are rendered
  if (instance->show_active_title && instance->active_title_label) {
    std::string active_title;
    for (const auto& pair : instance->windows) {
      if (pair.second.is_focused) {
        active_title = pair.second.title;
        break;
      }
    }
    
    // Check if label is already in container
    GtkWidget* parent = gtk_widget_get_parent(GTK_WIDGET(instance->active_title_label));
    bool is_packed = (parent == GTK_WIDGET(instance->container));
    
    if (!active_title.empty()) {
      gtk_label_set_text(instance->active_title_label, active_title.c_str());
      
      // Add to container if not already there
      if (!is_packed) {
        gtk_box_pack_start(instance->container, GTK_WIDGET(instance->active_title_label), FALSE, TRUE, 8);
      }
      
      // Always reorder to correct position (even on updates)
      if (instance->active_first) {
        gtk_box_reorder_child(instance->container, GTK_WIDGET(instance->active_title_label), 0);
      }
      
      gtk_widget_show(GTK_WIDGET(instance->active_title_label));
    } else {
      gtk_widget_hide(GTK_WIDGET(instance->active_title_label));
    }
  }
}

// Update in grouped mode (traditional taskbar)
static void update_grouped_mode(TaskbarInstance* instance) {
  // Build groups (app_id -> window IDs)
  std::map<std::string, std::vector<int>> app_groups;
  std::map<std::string, bool> has_focused;
  
  for (const auto& pair : instance->windows) {
    const Window& win = pair.second;
    app_groups[win.app_id].push_back(win.id);
    if (win.is_focused) {
      has_focused[win.app_id] = true;
    }
  }
  
  // Build ordered list and apply active-first/active-last logic
  std::vector<std::string> ordered_apps;
  std::string focused_app;
  bool has_focused_app = false;
  
  for (const auto& pair : app_groups) {
    ordered_apps.push_back(pair.first);
    if (has_focused[pair.first]) {
      focused_app = pair.first;
      has_focused_app = true;
    }
  }
  
  reorder_and_limit(ordered_apps, focused_app, has_focused_app,
                    instance->active_first, instance->active_last, instance->max_icons);
  
  // Remove groups that no longer exist OR exceed the limit
  std::set<std::string> ordered_set(ordered_apps.begin(), ordered_apps.end());
  std::vector<std::string> to_remove;
  for (auto& pair : instance->groups) {
    // Remove if window no longer exists OR not in our limited ordered list
    if (app_groups.find(pair.first) == app_groups.end() || 
        ordered_set.find(pair.first) == ordered_set.end()) {
      to_remove.push_back(pair.first);
    }
  }
  for (const auto& app_id : to_remove) {
    if (instance->groups[app_id].button) {
      gtk_widget_destroy(GTK_WIDGET(instance->groups[app_id].button));
    }
    instance->groups.erase(app_id);
  }
  
  // Update or create buttons for each app
  int position = 0;
  for (const auto& app_id : ordered_apps) {
    const auto& window_ids = app_groups[app_id];
    int count = window_ids.size();
    
    // Build tooltip text using tooltip_format
    std::string tooltip;
    if (instance->tooltip_enabled && !instance->tooltip_format.empty()) {
      for (size_t i = 0; i < window_ids.size() && i < 10; i++) {
        const Window& win = instance->windows[window_ids[i]];
        if (i > 0) tooltip += "\n";
        tooltip += format_tooltip(instance->tooltip_format, win);
      }
      if (window_ids.size() > 10) {
        tooltip += "\n... and " + std::to_string(window_ids.size() - 10) + " more";
      }
    }
    
    // Check if group exists
    if (instance->groups.find(app_id) != instance->groups.end()) {
      // Update existing group
      Group& group = instance->groups[app_id];
      group.window_ids = window_ids;
      
      // Update badge
      if (group.badge) {
        char badge_text[16];
        snprintf(badge_text, sizeof(badge_text), "%d", count);
        gtk_label_set_text(group.badge, badge_text);
        
        if (instance->show_window_count && count > 1) {
          gtk_widget_show(GTK_WIDGET(group.badge));
        } else {
          gtk_widget_hide(GTK_WIDGET(group.badge));
        }
      }
      
      // Update active/focused CSS class
      if (group.button) {
        GtkStyleContext* style_ctx = gtk_widget_get_style_context(GTK_WIDGET(group.button));
        if (has_focused[app_id]) {
          gtk_style_context_add_class(style_ctx, "active");
        } else {
          gtk_style_context_remove_class(style_ctx, "active");
        }
        
        // Update tooltip
        if (instance->tooltip_enabled && !tooltip.empty()) {
          gtk_widget_set_tooltip_text(GTK_WIDGET(group.button), tooltip.c_str());
        } else {
          gtk_widget_set_has_tooltip(GTK_WIDGET(group.button), FALSE);
        }
        
        // Update window IDs and app_id
        std::vector<int>* ids = new std::vector<int>(window_ids);
        g_object_set_data_full(G_OBJECT(group.button), "window_ids", ids, 
                               [](gpointer data) { delete static_cast<std::vector<int>*>(data); });
        std::string* app_id_ptr = new std::string(app_id);
        g_object_set_data_full(G_OBJECT(group.button), "app_id", app_id_ptr,
                               [](gpointer data) { delete static_cast<std::string*>(data); });
        
        // Reorder if needed
        gtk_box_reorder_child(instance->container, GTK_WIDGET(group.button), position);
      }
    } else {
      // Create new group
      Group new_group(app_id);
      new_group.window_ids = window_ids;
      
      GtkButton* button = GTK_BUTTON(gtk_button_new());
      gtk_button_set_relief(button, GTK_RELIEF_NONE);
      new_group.button = button;
      
      // No CSS classes - styling via widget name (#taskbar button)
      
      // Add active class if focused
      if (has_focused[app_id]) {
        gtk_style_context_add_class(
          gtk_widget_get_style_context(GTK_WIDGET(button)),
          "active"
        );
      }
      
      // Set tooltip
      if (instance->tooltip_enabled && !tooltip.empty()) {
        gtk_widget_set_tooltip_text(GTK_WIDGET(button), tooltip.c_str());
      }
      
      // Connect click handler
      std::vector<int>* ids = new std::vector<int>(window_ids);
      g_object_set_data_full(G_OBJECT(button), "window_ids", ids,
                             [](gpointer data) { delete static_cast<std::vector<int>*>(data); });
      std::string* app_id_ptr = new std::string(app_id);
      g_object_set_data_full(G_OBJECT(button), "app_id", app_id_ptr,
                             [](gpointer data) { delete static_cast<std::string*>(data); });
      g_signal_connect(button, "clicked", G_CALLBACK(on_button_clicked), instance);
      
      // Connect button press for middle click
      g_signal_connect(button, "button-press-event", G_CALLBACK(on_button_press), instance);
      
      // Use overlay for badge
      GtkOverlay* overlay = GTK_OVERLAY(gtk_overlay_new());
      
      // Load icon
      GtkImage* icon = load_icon_widget(app_id, instance);
      gtk_container_add(GTK_CONTAINER(overlay), GTK_WIDGET(icon));
      new_group.icon = icon;
      
      // Badge
      char badge_text[16];
      snprintf(badge_text, sizeof(badge_text), "%d", count);
      GtkLabel* badge = GTK_LABEL(gtk_label_new(badge_text));
      new_group.badge = badge;
      
      // No CSS class - styling via widget hierarchy (#taskbar button label)
      
      gtk_widget_set_halign(GTK_WIDGET(badge), GTK_ALIGN_START);
      gtk_widget_set_valign(GTK_WIDGET(badge), GTK_ALIGN_START);
      gtk_widget_set_margin_start(GTK_WIDGET(badge), 0);
      gtk_widget_set_margin_top(GTK_WIDGET(badge), 0);
      gtk_widget_set_margin_end(GTK_WIDGET(badge), 0);
      gtk_widget_set_margin_bottom(GTK_WIDGET(badge), 0);
      
      gtk_overlay_add_overlay(overlay, GTK_WIDGET(badge));
      
      // Always start with badge hidden
      gtk_widget_set_no_show_all(GTK_WIDGET(badge), TRUE);
      gtk_widget_hide(GTK_WIDGET(badge));
      
      // Show badge only if show-window-count is enabled AND count > 1
      if (instance->show_window_count && count > 1) {
        gtk_widget_show(GTK_WIDGET(badge));
      }
      
      // Show widgets individually (not show_all to avoid showing badge)
      gtk_widget_show(GTK_WIDGET(icon));
      gtk_widget_show(GTK_WIDGET(overlay));
      gtk_container_add(GTK_CONTAINER(button), GTK_WIDGET(overlay));
      gtk_widget_show(GTK_WIDGET(button));
      
      // Set cursor to pointer after widget is realized
      g_signal_connect(button, "realize", G_CALLBACK(+[](GtkWidget* widget, gpointer) {
        GdkWindow* window = gtk_widget_get_window(widget);
        if (window) {
          GdkDisplay* display = gdk_window_get_display(window);
          GdkCursor* cursor = gdk_cursor_new_from_name(display, "pointer");
          if (cursor) {
            gdk_window_set_cursor(window, cursor);
            g_object_unref(cursor);
          }
        }
      }), nullptr);
      
      gtk_box_pack_start(instance->container, GTK_WIDGET(button), FALSE, FALSE, 0);
      
      // Reorder the newly added button to the correct position
      gtk_box_reorder_child(instance->container, GTK_WIDGET(button), position);
      
      instance->groups[app_id] = new_group;
    }
    
    position++;
  }
}

// Update in ungrouped mode (each window separate)
static void update_ungrouped_mode(TaskbarInstance* instance) {
  // Build ordered list and apply active-first/active-last logic
  std::vector<int> ordered_windows;
  int focused_window_id = -1;
  bool has_focused_window = false;
  
  for (const auto& pair : instance->windows) {
    ordered_windows.push_back(pair.first);
    if (pair.second.is_focused) {
      focused_window_id = pair.first;
      has_focused_window = true;
    }
  }
  
  reorder_and_limit(ordered_windows, focused_window_id, has_focused_window,
                    instance->active_first, instance->active_last, instance->max_icons);
  
  // Remove buttons for windows no longer in ordered list
  std::set<int> ordered_set(ordered_windows.begin(), ordered_windows.end());
  std::vector<std::string> to_remove;
  for (auto& pair : instance->groups) {
    // Extract window_id from key "window_123"
    std::string key = pair.first;
    if (key.find("window_") == 0) {
      int window_id = std::stoi(key.substr(7));
      if (instance->windows.find(window_id) == instance->windows.end() ||
          ordered_set.find(window_id) == ordered_set.end()) {
        to_remove.push_back(key);
      }
    }
  }
  for (const auto& key : to_remove) {
    if (instance->groups[key].button) {
      gtk_widget_destroy(GTK_WIDGET(instance->groups[key].button));
    }
    instance->groups.erase(key);
  }
  
  // Update or create buttons for each window
  int position = 0;
  for (int window_id : ordered_windows) {
    const Window& win = instance->windows[window_id];
    std::string key = "window_" + std::to_string(window_id);
    
    // Check if button exists
    if (instance->groups.find(key) != instance->groups.end()) {
      // Update existing button
      Group& group = instance->groups[key];
      
      // Update active class
      if (group.button) {
        GtkStyleContext* style_ctx = gtk_widget_get_style_context(GTK_WIDGET(group.button));
        if (win.is_focused) {
          gtk_style_context_add_class(style_ctx, "active");
        } else {
          gtk_style_context_remove_class(style_ctx, "active");
        }
        
        // Update tooltip
        if (instance->tooltip_enabled && !instance->tooltip_format.empty()) {
          std::string formatted = format_tooltip(instance->tooltip_format, win);
          gtk_widget_set_tooltip_text(GTK_WIDGET(group.button), formatted.c_str());
        } else {
          gtk_widget_set_has_tooltip(GTK_WIDGET(group.button), FALSE);
        }
        
        // Update window IDs and app_id
        std::vector<int>* ids = new std::vector<int>();
        ids->push_back(window_id);
        g_object_set_data_full(G_OBJECT(group.button), "window_ids", ids,
                               [](gpointer data) { delete static_cast<std::vector<int>*>(data); });
        std::string* app_id_ptr = new std::string(win.app_id);
        g_object_set_data_full(G_OBJECT(group.button), "app_id", app_id_ptr,
                               [](gpointer data) { delete static_cast<std::string*>(data); });
        
        // Reorder if needed
        gtk_box_reorder_child(instance->container, GTK_WIDGET(group.button), position);
      }
    } else {
      // Create new button
      Group new_group(win.app_id);
      new_group.window_ids.push_back(window_id);
      
      GtkButton* button = GTK_BUTTON(gtk_button_new());
      gtk_button_set_relief(button, GTK_RELIEF_NONE);
      new_group.button = button;
      
      // Add active class if focused
      if (win.is_focused) {
        gtk_style_context_add_class(
          gtk_widget_get_style_context(GTK_WIDGET(button)),
          "active"
        );
      }
      
      // Set tooltip
      if (instance->tooltip_enabled && !instance->tooltip_format.empty()) {
        std::string formatted = format_tooltip(instance->tooltip_format, win);
        gtk_widget_set_tooltip_text(GTK_WIDGET(button), formatted.c_str());
      }
      
      // Connect click handler
      std::vector<int>* ids = new std::vector<int>();
      ids->push_back(window_id);
      g_object_set_data_full(G_OBJECT(button), "window_ids", ids,
                             [](gpointer data) { delete static_cast<std::vector<int>*>(data); });
      std::string* app_id_ptr = new std::string(win.app_id);
      g_object_set_data_full(G_OBJECT(button), "app_id", app_id_ptr,
                             [](gpointer data) { delete static_cast<std::string*>(data); });
      g_signal_connect(button, "clicked", G_CALLBACK(on_button_clicked), instance);
      
      // Connect button press for middle click
      g_signal_connect(button, "button-press-event", G_CALLBACK(on_button_press), instance);
      
      // Use overlay (no badge in ungrouped mode)
      GtkOverlay* overlay = GTK_OVERLAY(gtk_overlay_new());
      
      // Load icon
      GtkImage* icon = load_icon_widget(win.app_id, instance);
      
      gtk_widget_show(GTK_WIDGET(icon));
      gtk_widget_show(GTK_WIDGET(overlay));
      gtk_container_add(GTK_CONTAINER(overlay), GTK_WIDGET(icon));
      gtk_container_add(GTK_CONTAINER(button), GTK_WIDGET(overlay));
      gtk_widget_show(GTK_WIDGET(button));
      
      // Set cursor to pointer
      g_signal_connect(button, "realize", G_CALLBACK(+[](GtkWidget* widget, gpointer) {
        GdkWindow* window = gtk_widget_get_window(widget);
        if (window) {
          GdkDisplay* display = gdk_window_get_display(window);
          GdkCursor* cursor = gdk_cursor_new_from_name(display, "pointer");
          if (cursor) {
            gdk_window_set_cursor(window, cursor);
            g_object_unref(cursor);
          }
        }
      }), nullptr);
      
      gtk_box_pack_start(instance->container, GTK_WIDGET(button), FALSE, FALSE, 0);
      
      // Reorder the newly added button to the correct position
      gtk_box_reorder_child(instance->container, GTK_WIDGET(button), position);
      
      new_group.icon = icon;
      new_group.badge = nullptr;  // No badge in ungrouped mode
      instance->groups[key] = new_group;
    }
    
    position++;
  }
}

} // extern "C"
