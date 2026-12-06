import QtQuick
import QtQuick.Controls
import QtMultimedia

ApplicationWindow {
    id: webcamWindow
    width: windowWidth
    height: windowHeight
    visible: false
    color: "transparent"

    // Camera capture
    CaptureSession {
        id: captureSession
        camera: Camera {
            id: camera
            active: true
        }
        videoOutput: videoOutput
    }

    // Video output fills entire window
    VideoOutput {
        id: videoOutput
        anchors.fill: parent
        fillMode: VideoOutput.PreserveAspectCrop
        
        // Mirror the video (horizontal flip)
        transform: Scale {
            origin.x: videoOutput.width / 2
            xScale: -1
        }
        
        // Show window only when first frame arrives
        onSourceRectChanged: {
            if (!webcamWindow.visible && sourceRect.width > 0 && sourceRect.height > 0) {
                webcamWindow.visible = true
            }
        }
    }

    // Border overlay on top (no radius)
    Rectangle {
        anchors.fill: parent
        color: "transparent"
        border.color: accentColor
        border.width: 2
    }
}
