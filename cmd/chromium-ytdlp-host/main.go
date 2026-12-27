// hoopoo:summary=Native messaging host: download the URL sent by the yt-dlp Chromium extension
// hoopoo:hidden=true

package cmd_chromium_ytdlp_host

import (
  "encoding/binary"
  "encoding/json"
  "fmt"
  "io"
  "os"
  "os/exec"
  "path/filepath"
  "strconv"
  "strings"
  "syscall"

  "hoopoo/pkg/system/paths"
  "hoopoo/pkg/ytdlp"
  "hoopoo/pkg/media/video"
)

type nativeMessage struct {
  URL string `json:"url"`
}

func Run(argv []string) {
  if (len(argv)+1) > 1 && argv[0] == "--download" {
    if (len(argv)+1) < 3 {
      fmt.Fprintln(os.Stderr, "Error: --download requires URL argument")
      os.Exit(1)
    }
    downloadURL(argv[1])
    return
  }

  handleNativeMessaging()
}

func handleNativeMessaging() {
  var length uint32
  if err := binary.Read(os.Stdin, binary.LittleEndian, &length); err != nil {
    return
  }

  if length == 0 {
    return
  }

  payload := make([]byte, length)
  if _, err := io.ReadFull(os.Stdin, payload); err != nil {
    return
  }

  var msg nativeMessage
  if err := json.Unmarshal(payload, &msg); err != nil {
    return
  }

  if msg.URL == "" || !strings.HasPrefix(msg.URL, "http://") && !strings.HasPrefix(msg.URL, "https://") {
    return
  }

  response := []byte("{}")
  responseLen := uint32(len(response))
  binary.Write(os.Stdout, binary.LittleEndian, responseLen)
  os.Stdout.Write(response)

  cmd := exec.Command("hoopoo", "chromium", "ytdlp", "host", "--download", msg.URL)
  cmd.Stdin = nil
  cmd.Stdout = nil
  cmd.Stderr = nil
  cmd.SysProcAttr = &syscall.SysProcAttr{
    Setsid: true,
  }
  cmd.Start()
}

func downloadURL(url string) {
  downloadDir := os.Getenv("HOOPOO_YTDLP_DIR")
  if downloadDir == "" {
    home, _ := os.UserHomeDir()
    downloadDir = filepath.Join(home, "Videos")
  }

  iconPath := filepath.Join(paths.Hoopoo(), "default", "chromium", "extensions", "yt-dlp", "icon.png")

  // The glyph is for the waybar indicator only, so the initial notification
  // (shown while metadata is fetched) uses the icon image without a glyph.
  // Progress updates pass -g so the state file carries it for waybar.
  notifCmd := exec.Command("hoopoo", "notification", "send",
    "--print-id",
    "-i", iconPath,
    "-t", "300000",
    "Processing video",
    url,
  )
  output, err := notifCmd.Output()
  notifID := strings.TrimSpace(string(output))
  if err != nil {
    fmt.Fprintf(os.Stderr, "Error sending initial notification: %v\n", err)
    notifID = ""
  }

  opts := ytdlp.DownloadOptions{
    URL:         url,
    DownloadDir: downloadDir,
    OnProgress: func(percent int, title string) {
      if notifID == "" {
        return
      }
      // The progress coordinator updates in place, follows waybar restores,
      // and records dismissed operations for the waybar indicator. It returns
      // the current id, which changes if the notification was restored.
      cmd := exec.Command("hoopoo", "notification", "send",
        "-r", notifID,
        "-g", "",
        "-i", iconPath,
        "-p", strconv.Itoa(percent),
        title,
      )
      if out, err := cmd.Output(); err == nil {
        notifID = strings.TrimSpace(string(out))
      }
    },
  }

  result, err := ytdlp.Download(opts)

  // Generate thumbnail while download just completed (before dismissing progress)
  var thumbnailPath string
  if err == nil && result != nil && result.FilePath != "" {
    thumbnailPath, _ = video.GenerateVideoThumbnail(result.FilePath)
  }

  // Finish the progress notification: clears any waybar state, then removes it
  if notifID != "" {
    exec.Command("hoopoo", "notification", "send",
      "-r", notifID, "-i", iconPath, "-p", "100", "Processing video").Run()
    exec.Command("makoctl", "dismiss", "-n", notifID).Run()
  }

  // Handle errors
  if err != nil {
    showErrorNotification(url, err)
    return
  }

  // Show completion with pre-generated thumbnail
  if result != nil && result.FilePath != "" {
    showCompletionNotification(result.FilePath, result.Title, thumbnailPath)
  } else {
    showErrorNotification(url, fmt.Errorf("no video file downloaded"))
  }
}

func showCompletionNotification(filePath, title, thumbnailPath string) {
  if title == "" {
    title = ytdlp.TitleFromFile(filePath)
  }

  if len(title) > 45 {
    title = title[:45] + "…"
  }

  // Clean up thumbnail after notification
  if thumbnailPath != "" {
    defer os.Remove(thumbnailPath)
  }

  // Build notification command
  args := []string{"notification", "send", "-A", "default=Open"}

  // Only add icon if thumbnail was generated
  if thumbnailPath != "" {
    args = append(args, "-i", thumbnailPath)
  }

  args = append(args, "Download complete", title)

  cmd := exec.Command("hoopoo", args...)
  output, _ := cmd.Output()
  action := strings.TrimSpace(string(output))

  if action == "default" {
    exec.Command("mpv", filePath).Start()
  }
}

func showErrorNotification(url string, err error) {
  headline := "Download failed"
  description := err.Error()

  // Check for common error patterns in yt-dlp output
  errStr := strings.ToLower(description)
  switch {
  case strings.Contains(errStr, "video unavailable"), strings.Contains(errStr, "private video"):
    headline = "Video not available"
    description = "This video cannot be downloaded"
  case strings.Contains(errStr, "no space left"), strings.Contains(errStr, "disk quota"):
    headline = "No disk space"
    description = "Free up space and try again"
  case strings.Contains(errStr, "network"), strings.Contains(errStr, "timed out"), strings.Contains(errStr, "connection"):
    headline = "Network error"
    description = "Check your internet connection"
  case strings.Contains(errStr, "no video file downloaded"):
    description = "Could not download video"
  case strings.Contains(errStr, "error starting yt-dlp"):
    headline = "yt-dlp not found"
    description = "Run: hoopoo install chromium-ytdlp"
  }

  exec.Command("hoopoo", "notification", "send",
    "-u", "critical",
    "-t", "10000",
    headline,
    description,
  ).Run()
}
