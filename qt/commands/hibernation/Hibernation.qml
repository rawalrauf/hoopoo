import QtQuick
import QtQuick.Controls

ApplicationWindow {
    id: hibernationWindow
    visible: false
    color: "transparent"

    Rectangle {
        anchors.fill: parent
        color: backgroundColor

        Image {
            anchors.centerIn: parent
            source: logoPath
            width: sourceSize.width > 0 ? Math.min(sourceSize.width / displayScale, parent.width * 0.8) : 800 / displayScale
            height: sourceSize.width > 0 ? Math.round(width * sourceSize.height / sourceSize.width) : 150 / displayScale
            fillMode: Image.PreserveAspectFit
            smooth: true
            antialiasing: true
        }
    }
}
