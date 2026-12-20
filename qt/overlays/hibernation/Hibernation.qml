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
            width: 800 / displayScale
            height: 150 / displayScale
            fillMode: Image.PreserveAspectFit
            smooth: true
            antialiasing: true
        }
    }
}
