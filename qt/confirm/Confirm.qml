import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15
import QtQuick.Window 2.15

ApplicationWindow {
    id: window
    visible: true
    width: 420
    height: contentColumn.implicitHeight + 56
    minimumHeight: 240
    maximumHeight: 400
    title: dialogTitle

    flags: Qt.Dialog | Qt.WindowStaysOnTopHint
    color: themeBackground

    // Apply font globally
    font.family: themeFontFamily
    font.pixelSize: 13

    // Center on screen
    Component.onCompleted: {
        x = (Screen.desktopAvailableWidth - width) / 2
        y = (Screen.desktopAvailableHeight - height) / 2
        cancelButton.forceActiveFocus()
    }

    // Close on Escape key
    Shortcut {
        sequence: "Escape"
        onActivated: Qt.exit(1)
    }

    ColumnLayout {
        id: contentColumn
        anchors.fill: parent
        anchors.margins: 10
        spacing: 0

        // Icon at top with colored gradient background
        Item {
            Layout.alignment: Qt.AlignHCenter
            width: 48
            height: 48

            // Outer ring (fade effect)
            Rectangle {
                anchors.centerIn: parent
                width: 48
                height: 48
                radius: 24
                color: themeAccent
                opacity: 0.15
            }

            // Middle ring
            Rectangle {
                anchors.centerIn: parent
                width: 38
                height: 38
                radius: 19
                color: themeAccent
                opacity: 0.25
            }

            // Inner circle (solid)
            Rectangle {
                anchors.centerIn: parent
                width: 28
                height: 28
                radius: 14
                color: themeAccent

                // Question mark
                Label {
                    anchors.centerIn: parent
                    text: "?"
                    font.pixelSize: 18
                    font.bold: true
                    color: themeBackground
                }
            }
        }

        // Title/Heading
        Label {
            text: dialogTitle
            font.pixelSize: 18
            font.bold: true
            Layout.fillWidth: true
            horizontalAlignment: Text.AlignHCenter
            color: themeForeground
        }

        // Message text (scrollable if too long)
        Item {
            Layout.fillWidth: true
            Layout.preferredHeight: Math.min(messageLabel.contentHeight, 120)
            Layout.maximumHeight: 120

            ScrollView {
                anchors.fill: parent
                clip: true

                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                ScrollBar.vertical.policy: ScrollBar.AsNeeded

                Label {
                    id: messageLabel
                    width: parent.parent.width
                    text: dialogMessage
                    font.pixelSize: 13
                    horizontalAlignment: Text.AlignHCenter
                    color: themeForeground
                    opacity: 0.8
                    wrapMode: Text.WordWrap
                    lineHeight: 1.4
                }
            }
        }

        // Buttons
        RowLayout {
            Layout.alignment: Qt.AlignHCenter
            Layout.fillWidth: false
            spacing: 15

            Button {
                id: cancelButton
                text: cancelButtonLabel
                implicitWidth: 160
                implicitHeight: 40
                focus: true

                background: Rectangle {
                    color: parent.pressed ? Qt.darker(themeBackground, 1.3) :
                           parent.hovered ? Qt.lighter(themeBackground, 1.25) :
                           themeBackground
                    border.color: themeColor8
                    border.width: 1
                    radius: 8
                }

                contentItem: Text {
                    text: parent.text
                    font.family: parent.font.family
                    font.pixelSize: 15
                    font.weight: Font.bold
                    color: themeForeground
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                }

                onClicked: {
                    Qt.exit(1)
                }

                Keys.onReturnPressed: clicked()
                Keys.onEnterPressed: clicked()
            }

            Button {
                id: okButton
                text: okButtonLabel
                implicitWidth: 160
                implicitHeight: 40

                background: Rectangle {
                    color: parent.pressed ? Qt.darker(themeAccent, 1.2) :
                           parent.hovered ? Qt.lighter(themeAccent, 1.1) :
                           themeAccent
                    radius: 8
                }

                contentItem: Text {
                    text: parent.text
                    font.family: parent.font.family
                    font.pixelSize: 15
                    font.weight: Font.Medium
                    color: themeBackground
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                }

                onClicked: {
                    Qt.exit(0)
                }

                Keys.onReturnPressed: clicked()
                Keys.onEnterPressed: clicked()
            }
        }
    }

    // Auto-revert timer
    Timer {
        interval: dialogTimeout * 1000
        running: dialogTimeout > 0
        repeat: false
        onTriggered: {
            Qt.exit(1)
        }
    }
}
